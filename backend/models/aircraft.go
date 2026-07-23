package models

import (
	"database/sql"
	"errors"
	"fmt"

	"voucher-backend/db"
	"voucher-backend/types"
)

// ErrAircraftNotFound is returned when a code has no row in the master table.
var ErrAircraftNotFound = errors.New("aircraft not found")

const aircraftColumns = `code, name, row_start, row_end, seat_letters`

// GetAllAircrafts returns every master seat layout, ordered by code so the
// frontend renders a stable dropdown across requests.
func GetAllAircrafts() ([]types.Aircraft, error) {
	const q = `SELECT ` + aircraftColumns + ` FROM aircrafts ORDER BY code`

	rows, err := db.DB.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query aircrafts: %w", err)
	}
	defer rows.Close()

	aircrafts := make([]types.Aircraft, 0)
	for rows.Next() {
		var a types.Aircraft
		if err := rows.Scan(&a.Code, &a.Name, &a.RowStart, &a.RowEnd, &a.SeatLetters); err != nil {
			return nil, fmt.Errorf("scan aircraft: %w", err)
		}
		aircrafts = append(aircrafts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate aircrafts: %w", err)
	}

	return aircrafts, nil
}

// GetAircraftByCode looks up a single layout, returning ErrAircraftNotFound when
// the code is not in the master table so callers can answer 400 instead of 500.
func GetAircraftByCode(code string) (types.Aircraft, error) {
	const q = `SELECT ` + aircraftColumns + ` FROM aircrafts WHERE code = ?`

	var a types.Aircraft
	err := db.DB.QueryRow(q, code).
		Scan(&a.Code, &a.Name, &a.RowStart, &a.RowEnd, &a.SeatLetters)

	if errors.Is(err, sql.ErrNoRows) {
		return types.Aircraft{}, ErrAircraftNotFound
	}
	if err != nil {
		return types.Aircraft{}, fmt.Errorf("query aircraft %s: %w", code, err)
	}

	return a, nil
}
