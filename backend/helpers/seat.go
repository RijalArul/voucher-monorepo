package helpers

// GenerateSeats picks constants.SeatCount seats in distinct rows for an aircraft,
// returning them in assignment order (the caller persists that order as position).
// Must reject layouts where SeatCount exceeds the available rows rather than
// looping to find them. Implemented in issue #4.
