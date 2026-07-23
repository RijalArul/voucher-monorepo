package models

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"voucher-backend/db"
	"voucher-backend/types"
)

// setupDB points the shared db.DB at a throwaway SQLite file and runs the real
// migration, so these tests exercise the actual schema, indexes and seed data
// rather than a hand-written approximation of them.
func setupDB(t *testing.T) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")
	if err := db.Open(path); err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
}

func sampleVoucher() types.Voucher {
	return types.Voucher{
		CrewName:     "Sarah",
		CrewID:       "98123",
		FlightNumber: "GA102",
		FlightDate:   "2025-07-12",
		AircraftType: "ATR",
	}
}

func TestGetAllAircraftsReturnsSeededLayouts(t *testing.T) {
	setupDB(t)

	aircrafts, err := GetAllAircrafts()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(aircrafts) != 3 {
		t.Fatalf("got %d aircrafts, want the 3 seeded rows: %+v", len(aircrafts), aircrafts)
	}

	// Ordered by code, which is what keeps the frontend dropdown stable.
	want := []string{"ATR", "Airbus 320", "Boeing 737 Max"}
	for i, code := range want {
		if aircrafts[i].Code != code {
			t.Errorf("position %d: got code %q, want %q", i, aircrafts[i].Code, code)
		}
	}
}

func TestGetAircraftByCode(t *testing.T) {
	setupDB(t)

	got, err := GetAircraftByCode("ATR")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := types.Aircraft{Code: "ATR", Name: "ATR", RowStart: 1, RowEnd: 18, SeatLetters: "ACDF"}
	if got.Code != want.Code || got.RowStart != want.RowStart ||
		got.RowEnd != want.RowEnd || got.SeatLetters != want.SeatLetters {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// A missing code must be distinguishable from a database failure, since the
// controller answers 400 for one and 500 for the other.
func TestGetAircraftByCodeUnknown(t *testing.T) {
	setupDB(t)

	_, err := GetAircraftByCode("Concorde")
	if !errors.Is(err, ErrAircraftNotFound) {
		t.Fatalf("got %v, want ErrAircraftNotFound", err)
	}
}

func TestCheckExists(t *testing.T) {
	setupDB(t)

	v := sampleVoucher()

	exists, err := CheckExists(v.FlightNumber, v.FlightDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exists {
		t.Fatal("empty database reported an existing voucher")
	}

	if _, err := CreateVoucher(v, []string{"3B", "7C", "14D"}); err != nil {
		t.Fatalf("create voucher: %v", err)
	}

	exists, err = CheckExists(v.FlightNumber, v.FlightDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exists {
		t.Fatal("stored voucher was not reported as existing")
	}

	// The same flight on another date is a different voucher.
	exists, err = CheckExists(v.FlightNumber, "2025-07-13")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exists {
		t.Fatal("a different date must not count as an existing voucher")
	}
}

// Seat order is meaningful, and SQLite guarantees none without ORDER BY, so this
// asserts the round trip preserves the order the seats were assigned in.
func TestCreateVoucherPreservesSeatOrder(t *testing.T) {
	setupDB(t)

	seats := []string{"14D", "3B", "7C"}

	id, err := CreateVoucher(sampleVoucher(), seats)
	if err != nil {
		t.Fatalf("create voucher: %v", err)
	}

	got, err := GetSeatsByVoucherID(id)
	if err != nil {
		t.Fatalf("read seats: %v", err)
	}

	if len(got) != len(seats) {
		t.Fatalf("got %d seats, want %d: %v", len(got), len(seats), got)
	}
	for i := range seats {
		if got[i] != seats[i] {
			t.Fatalf("seat order changed: got %v, want %v", got, seats)
		}
	}
}

func TestCreateVoucherStoresCreatedAtEpochMillis(t *testing.T) {
	setupDB(t)

	before := time.Now().UTC().UnixMilli()
	id, err := CreateVoucher(sampleVoucher(), []string{"3B", "7C", "14D"})
	if err != nil {
		t.Fatalf("create voucher: %v", err)
	}
	after := time.Now().UTC().UnixMilli()

	var createdAt int64
	err = db.DB.QueryRow(`SELECT created_at FROM vouchers WHERE id = ?`, id).Scan(&createdAt)
	if err != nil {
		t.Fatalf("read created_at: %v", err)
	}

	if createdAt < before || createdAt > after {
		t.Fatalf("created_at %d outside the window [%d,%d]; not epoch millis?",
			createdAt, before, after)
	}
}

// The dedup rule: a second voucher for the same flight and date is refused by the
// UNIQUE index, and surfaces as ErrVoucherExists rather than a raw driver error.
func TestCreateVoucherRejectsDuplicate(t *testing.T) {
	setupDB(t)

	v := sampleVoucher()
	if _, err := CreateVoucher(v, []string{"3B", "7C", "14D"}); err != nil {
		t.Fatalf("first create: %v", err)
	}

	_, err := CreateVoucher(v, []string{"1A", "2C", "4F"})
	if !errors.Is(err, ErrVoucherExists) {
		t.Fatalf("got %v, want ErrVoucherExists", err)
	}

	// The rejected attempt must leave nothing behind.
	var vouchers, seats int
	db.DB.QueryRow(`SELECT COUNT(*) FROM vouchers`).Scan(&vouchers)
	db.DB.QueryRow(`SELECT COUNT(*) FROM voucher_seats`).Scan(&seats)

	if vouchers != 1 {
		t.Errorf("got %d vouchers, want 1", vouchers)
	}
	if seats != 3 {
		t.Errorf("got %d seats, want 3", seats)
	}
}

// Two requests racing past the /api/check pre-check must not both persist: the
// UNIQUE index is the backstop that makes exactly one of them win.
func TestCreateVoucherConcurrentRace(t *testing.T) {
	setupDB(t)

	const attempts = 8

	var wg sync.WaitGroup
	results := make([]error, attempts)

	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, results[i] = CreateVoucher(sampleVoucher(), []string{"3B", "7C", "14D"})
		}(i)
	}
	wg.Wait()

	var succeeded, rejected int
	for i, err := range results {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, ErrVoucherExists):
			rejected++
		default:
			t.Errorf("attempt %d failed with an unexpected error: %v", i, err)
		}
	}

	if succeeded != 1 {
		t.Fatalf("got %d successful writes, want exactly 1 (rejected %d)", succeeded, rejected)
	}

	var vouchers int
	db.DB.QueryRow(`SELECT COUNT(*) FROM vouchers`).Scan(&vouchers)
	if vouchers != 1 {
		t.Fatalf("got %d rows in vouchers, want 1", vouchers)
	}
}

// Atomicity: the seat insert below violates UNIQUE(voucher_id, seat), so the
// whole transaction must roll back and leave no partially written voucher.
func TestCreateVoucherIsAtomicOnSeatFailure(t *testing.T) {
	setupDB(t)

	_, err := CreateVoucher(sampleVoucher(), []string{"3B", "3B", "7C"})
	if err == nil {
		t.Fatal("want an error for duplicate seats on one voucher, got nil")
	}

	var vouchers, seats int
	db.DB.QueryRow(`SELECT COUNT(*) FROM vouchers`).Scan(&vouchers)
	db.DB.QueryRow(`SELECT COUNT(*) FROM voucher_seats`).Scan(&seats)

	if vouchers != 0 {
		t.Errorf("got %d vouchers after a failed write, want 0 (transaction leaked)", vouchers)
	}
	if seats != 0 {
		t.Errorf("got %d seats after a failed write, want 0 (transaction leaked)", seats)
	}
}

// No voucher may exist without the seats that belong to it.
func TestCreateVoucherNeverLeavesVoucherWithoutSeats(t *testing.T) {
	setupDB(t)

	if _, err := CreateVoucher(sampleVoucher(), []string{"3B", "7C", "14D"}); err != nil {
		t.Fatalf("create voucher: %v", err)
	}

	var orphans int
	err := db.DB.QueryRow(`
		SELECT COUNT(*) FROM vouchers v
		WHERE NOT EXISTS (SELECT 1 FROM voucher_seats s WHERE s.voucher_id = v.id)
	`).Scan(&orphans)
	if err != nil {
		t.Fatalf("count orphans: %v", err)
	}

	if orphans != 0 {
		t.Fatalf("got %d vouchers with no seats, want 0", orphans)
	}
}

func TestGetSeatsByVoucherIDUnknown(t *testing.T) {
	setupDB(t)

	seats, err := GetSeatsByVoucherID(999)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(seats) != 0 {
		t.Fatalf("got %v, want no seats for an unknown voucher", seats)
	}
}
