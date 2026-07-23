package helpers

import (
	"strconv"
	"strings"
	"testing"

	"voucher-backend/constants"
	"voucher-backend/types"
)

// seeded layouts mirror the master data so the tests fail if the real seed and
// the assumptions here ever drift apart.
var (
	atr     = types.Aircraft{Code: "ATR", Name: "ATR", RowStart: 1, RowEnd: 18, SeatLetters: "ACDF"}
	airbus  = types.Aircraft{Code: "Airbus 320", Name: "Airbus 320", RowStart: 1, RowEnd: 32, SeatLetters: "ABCDEF"}
	boeing  = types.Aircraft{Code: "Boeing 737 Max", Name: "Boeing 737 Max", RowStart: 1, RowEnd: 32, SeatLetters: "ABCDEF"}
	layouts = []types.Aircraft{atr, airbus, boeing}
)

// parseSeat splits "12C" into row 12 and letter 'C'. It fails the test rather
// than returning an error: a seat that will not parse is already a bug.
func parseSeat(t *testing.T, seat string) (int, rune) {
	t.Helper()

	if len(seat) < 2 {
		t.Fatalf("seat %q is too short to hold a row and a letter", seat)
	}

	letter := rune(seat[len(seat)-1])
	row, err := strconv.Atoi(seat[:len(seat)-1])
	if err != nil {
		t.Fatalf("seat %q has a non-numeric row: %v", seat, err)
	}

	return row, letter
}

// TestGenerateSeatsDistinctRows is the core guarantee: no two seats on a voucher
// may share a row. Repeated over many draws because a single pass would pass by
// luck even with a broken picker.
func TestGenerateSeatsDistinctRows(t *testing.T) {
	const draws = 10000

	for _, aircraft := range layouts {
		t.Run(aircraft.Code, func(t *testing.T) {
			for i := 0; i < draws; i++ {
				seats, err := GenerateSeats(aircraft)
				if err != nil {
					t.Fatalf("draw %d: unexpected error: %v", i, err)
				}

				seen := make(map[int]string, len(seats))
				for _, seat := range seats {
					row, _ := parseSeat(t, seat)
					if other, dup := seen[row]; dup {
						t.Fatalf("draw %d: seats %s and %s share row %d (got %v)",
							i, other, seat, row, seats)
					}
					seen[row] = seat
				}
			}
		})
	}
}

// TestGenerateSeatsValidForAircraft covers the rule that makes 5B invalid on an
// ATR: letters come from the aircraft layout, and rows stay inside its range.
func TestGenerateSeatsValidForAircraft(t *testing.T) {
	const draws = 10000

	for _, aircraft := range layouts {
		t.Run(aircraft.Code, func(t *testing.T) {
			for i := 0; i < draws; i++ {
				seats, err := GenerateSeats(aircraft)
				if err != nil {
					t.Fatalf("draw %d: unexpected error: %v", i, err)
				}

				for _, seat := range seats {
					row, letter := parseSeat(t, seat)

					if row < aircraft.RowStart || row > aircraft.RowEnd {
						t.Fatalf("draw %d: seat %s row %d outside [%d,%d]",
							i, seat, row, aircraft.RowStart, aircraft.RowEnd)
					}

					if !strings.ContainsRune(aircraft.SeatLetters, letter) {
						t.Fatalf("draw %d: seat %s letter %c not in layout %q",
							i, seat, letter, aircraft.SeatLetters)
					}
				}
			}
		})
	}
}

// TestGenerateSeatsCount pins the count to constants.SeatCount, so a bumped
// constant fails loudly here rather than silently shipping the wrong seat count.
func TestGenerateSeatsCount(t *testing.T) {
	for _, aircraft := range layouts {
		t.Run(aircraft.Code, func(t *testing.T) {
			seats, err := GenerateSeats(aircraft)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(seats) != constants.SeatCount {
				t.Fatalf("got %d seats, want constants.SeatCount (%d): %v",
					len(seats), constants.SeatCount, seats)
			}
		})
	}
}

// TestGenerateSeatsFeasibilityGuard is the reason the guard exists: a layout with
// fewer rows than seats cannot satisfy the distinct-row rule, so it must return
// an error. If the guard regresses into a retry loop this test hangs instead of
// failing, which is itself the signal.
func TestGenerateSeatsFeasibilityGuard(t *testing.T) {
	tooFewRows := types.Aircraft{
		Code:        "TINY",
		Name:        "Tiny",
		RowStart:    1,
		RowEnd:      constants.SeatCount - 1,
		SeatLetters: "ABC",
	}

	seats, err := GenerateSeats(tooFewRows)
	if err == nil {
		t.Fatalf("want error for %d rows and %d seats, got seats %v",
			tooFewRows.RowEnd-tooFewRows.RowStart+1, constants.SeatCount, seats)
	}
}

// TestGenerateSeatsExactlyEnoughRows is the boundary next to the guard: a layout
// with exactly SeatCount rows is satisfiable, and must use every row once.
func TestGenerateSeatsExactlyEnoughRows(t *testing.T) {
	exact := types.Aircraft{
		Code:        "EXACT",
		Name:        "Exact",
		RowStart:    1,
		RowEnd:      constants.SeatCount,
		SeatLetters: "AB",
	}

	seats, err := GenerateSeats(exact)
	if err != nil {
		t.Fatalf("unexpected error for exactly enough rows: %v", err)
	}

	seen := make(map[int]bool, len(seats))
	for _, seat := range seats {
		row, _ := parseSeat(t, seat)
		if seen[row] {
			t.Fatalf("row %d reused when every row was needed: %v", row, seats)
		}
		seen[row] = true
	}

	if len(seen) != constants.SeatCount {
		t.Fatalf("got %d distinct rows, want %d: %v", len(seen), constants.SeatCount, seats)
	}
}

// TestGenerateSeatsEmptyLetters guards the other unsatisfiable layout: no letters
// means no seat can be named at all.
func TestGenerateSeatsEmptyLetters(t *testing.T) {
	noLetters := types.Aircraft{
		Code: "NOLETTERS", Name: "No Letters", RowStart: 1, RowEnd: 30, SeatLetters: "",
	}

	if _, err := GenerateSeats(noLetters); err == nil {
		t.Fatal("want error for an aircraft with no seat letters, got nil")
	}
}

// TestGenerateSeatsCoversRowRange checks the picker is not biased to a corner of
// the cabin: across many draws every row in the range should appear at least once.
// A shuffle that only ever touched the first rows would still pass the distinct
// row test, so this is what catches that class of bug.
func TestGenerateSeatsCoversRowRange(t *testing.T) {
	const draws = 5000

	for _, aircraft := range layouts {
		t.Run(aircraft.Code, func(t *testing.T) {
			seen := make(map[int]bool)
			for i := 0; i < draws; i++ {
				seats, err := GenerateSeats(aircraft)
				if err != nil {
					t.Fatalf("draw %d: unexpected error: %v", i, err)
				}
				for _, seat := range seats {
					row, _ := parseSeat(t, seat)
					seen[row] = true
				}
			}

			for row := aircraft.RowStart; row <= aircraft.RowEnd; row++ {
				if !seen[row] {
					t.Errorf("row %d never picked in %d draws", row, draws)
				}
			}
		})
	}
}

// TestGenerateSeatsVaries is a sanity check that the generator is actually random:
// a constant result would satisfy every rule above while being useless.
func TestGenerateSeatsVaries(t *testing.T) {
	const draws = 200

	results := make(map[string]bool, draws)
	for i := 0; i < draws; i++ {
		seats, err := GenerateSeats(airbus)
		if err != nil {
			t.Fatalf("draw %d: unexpected error: %v", i, err)
		}
		results[strings.Join(seats, ",")] = true
	}

	if len(results) == 1 {
		t.Fatal("generator returned an identical result on every draw")
	}
}
