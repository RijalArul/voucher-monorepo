package db

import "fmt"

// schemaStatements is the full schema, written idempotently so Migrate can run
// on every startup without guarding against an already-migrated database.
var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS aircrafts (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		code         TEXT    NOT NULL UNIQUE,
		name         TEXT    NOT NULL,
		row_start    INTEGER NOT NULL,
		row_end      INTEGER NOT NULL,
		seat_letters TEXT    NOT NULL
	)`,

	`CREATE TABLE IF NOT EXISTS vouchers (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		crew_name     TEXT    NOT NULL,
		crew_id       TEXT    NOT NULL,
		flight_number TEXT    NOT NULL,
		flight_date   TEXT    NOT NULL,
		aircraft_type TEXT    NOT NULL REFERENCES aircrafts(code),
		created_at    INTEGER NOT NULL
	)`,

	// Dedup rule for (flight_number, flight_date) and the backstop for two
	// requests racing past /api/check: the loser's INSERT fails here.
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_vouchers_flight
		ON vouchers(flight_number, flight_date)`,

	`CREATE TABLE IF NOT EXISTS voucher_seats (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		voucher_id INTEGER NOT NULL REFERENCES vouchers(id) ON DELETE CASCADE,
		position   INTEGER NOT NULL,
		seat       TEXT    NOT NULL
	)`,

	`CREATE UNIQUE INDEX IF NOT EXISTS idx_voucher_seats_seat
		ON voucher_seats(voucher_id, seat)`,

	// position also guarantees a deterministic seat order when queried with
	// ORDER BY position; SQLite gives no ordering otherwise.
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_voucher_seats_position
		ON voucher_seats(voucher_id, position)`,

	`CREATE INDEX IF NOT EXISTS idx_voucher_seats_voucher
		ON voucher_seats(voucher_id)`,
}

// seedAircrafts is the master seat-layout data. Codes are stable identifiers,
// so re-seeding on restart is a no-op via INSERT OR IGNORE on the UNIQUE code.
var seedAircrafts = []struct {
	Code        string
	Name        string
	RowStart    int
	RowEnd      int
	SeatLetters string
}{
	{"ATR", "ATR", 1, 18, "ACDF"},
	{"Airbus 320", "Airbus 320", 1, 32, "ABCDEF"},
	{"Boeing 737 Max", "Boeing 737 Max", 1, 32, "ABCDEF"},
}

// Migrate creates the schema and seeds master data. Safe to call on every start.
func Migrate() error {
	if DB == nil {
		return fmt.Errorf("migrate: database not opened")
	}

	for _, stmt := range schemaStatements {
		if _, err := DB.Exec(stmt); err != nil {
			return fmt.Errorf("migrate schema: %w", err)
		}
	}

	return seed()
}

func seed() error {
	tx, err := DB.Begin()
	if err != nil {
		return fmt.Errorf("seed aircrafts: %w", err)
	}
	defer tx.Rollback()

	const q = `INSERT OR IGNORE INTO aircrafts (code, name, row_start, row_end, seat_letters)
		VALUES (?, ?, ?, ?, ?)`

	for _, a := range seedAircrafts {
		if _, err := tx.Exec(q, a.Code, a.Name, a.RowStart, a.RowEnd, a.SeatLetters); err != nil {
			return fmt.Errorf("seed aircraft %s: %w", a.Code, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("seed aircrafts: %w", err)
	}
	return nil
}
