package helpers

import (
	"fmt"
	"math/rand"

	"voucher-backend/constants"
	"voucher-backend/types"
)

// GenerateSeats picks constants.SeatCount seats in distinct rows for an aircraft,
// returning them in assignment order (the caller persists that order as position).
// Letters come from the aircraft layout, so a seat is always valid for that model
// (e.g. an ATR never yields column B).
func GenerateSeats(a types.Aircraft) ([]string, error) {
	letters := []rune(a.SeatLetters)
	if len(letters) == 0 {
		return nil, fmt.Errorf("aircraft %s has no seat letters", a.Code)
	}

	totalRows := a.RowEnd - a.RowStart + 1
	// Feasibility guard: distinct rows are required, so asking for more seats than
	// rows is unsatisfiable. Fail fast instead of looping forever hunting rows.
	if totalRows < constants.SeatCount {
		return nil, fmt.Errorf(
			"aircraft %s has %d rows, cannot assign %d seats in distinct rows",
			a.Code, totalRows, constants.SeatCount,
		)
	}

	// Partial Fisher-Yates over the row range: distinct rows by construction,
	// no rejection sampling and no retry loop.
	rows := make([]int, totalRows)
	for i := range rows {
		rows[i] = a.RowStart + i
	}
	for i := 0; i < constants.SeatCount; i++ {
		j := i + rand.Intn(totalRows-i)
		rows[i], rows[j] = rows[j], rows[i]
	}

	seats := make([]string, 0, constants.SeatCount)
	for i := 0; i < constants.SeatCount; i++ {
		letter := letters[rand.Intn(len(letters))]
		seats = append(seats, fmt.Sprintf("%d%c", rows[i], letter))
	}

	return seats, nil
}
