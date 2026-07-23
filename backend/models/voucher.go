package models

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"voucher-backend/db"
	"voucher-backend/types"
)

// ErrVoucherExists means a voucher already covers this (flight_number, flight_date).
// It is returned both by the up-front check and by the UNIQUE index backstop when
// two requests race past that check.
var ErrVoucherExists = errors.New("voucher already exists for this flight and date")

// CheckExists reports whether a voucher covers the flight on that date.
func CheckExists(flightNumber, flightDate string) (bool, error) {
	const q = `SELECT EXISTS(
		SELECT 1 FROM vouchers WHERE flight_number = ? AND flight_date = ?
	)`

	var exists bool
	if err := db.DB.QueryRow(q, flightNumber, flightDate).Scan(&exists); err != nil {
		return false, fmt.Errorf("check voucher exists: %w", err)
	}
	return exists, nil
}

// CreateVoucher persists a voucher and its seats in a single transaction, so a
// voucher is never stored without the seats that belong to it. Seat order is
// preserved by writing the slice index as position.
func CreateVoucher(v types.Voucher, seats []string) (int64, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin create voucher: %w", err)
	}
	defer tx.Rollback()

	const insertVoucher = `INSERT INTO vouchers
		(crew_name, crew_id, flight_number, flight_date, aircraft_type, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`

	res, err := tx.Exec(insertVoucher,
		v.CrewName, v.CrewID, v.FlightNumber, v.FlightDate, v.AircraftType,
		time.Now().UTC().UnixMilli(),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrVoucherExists
		}
		return 0, fmt.Errorf("insert voucher: %w", err)
	}

	voucherID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("voucher id: %w", err)
	}

	const insertSeat = `INSERT INTO voucher_seats (voucher_id, position, seat)
		VALUES (?, ?, ?)`

	for position, seat := range seats {
		if _, err := tx.Exec(insertSeat, voucherID, position, seat); err != nil {
			return 0, fmt.Errorf("insert seat %s: %w", seat, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit create voucher: %w", err)
	}

	return voucherID, nil
}

// GetSeatsByVoucherID returns the seats in assignment order. SQLite gives no
// ordering guarantee without ORDER BY, so the response would otherwise be
// non-deterministic.
func GetSeatsByVoucherID(voucherID int64) ([]string, error) {
	const q = `SELECT seat FROM voucher_seats WHERE voucher_id = ? ORDER BY position`

	rows, err := db.DB.Query(q, voucherID)
	if err != nil {
		return nil, fmt.Errorf("query seats: %w", err)
	}
	defer rows.Close()

	seats := make([]string, 0)
	for rows.Next() {
		var seat string
		if err := rows.Scan(&seat); err != nil {
			return nil, fmt.Errorf("scan seat: %w", err)
		}
		seats = append(seats, seat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate seats: %w", err)
	}

	return seats, nil
}

// isUniqueViolation detects the UNIQUE constraint failure. modernc.org/sqlite
// exposes no typed sentinel for it, so the driver message is matched instead.
func isUniqueViolation(err error) bool {
	return strings.Contains(strings.ToUpper(err.Error()), "UNIQUE CONSTRAINT FAILED")
}
