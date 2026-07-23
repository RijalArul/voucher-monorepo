package types

// Voucher is a generated seat assignment for a flight.
// Seats are stored in the voucher_seats child table, not as columns here,
// so the seat count can change without an ALTER TABLE.
type Voucher struct {
	ID           int64    `json:"id"`
	CrewName     string   `json:"crewName"`
	CrewID       string   `json:"crewId"`
	FlightNumber string   `json:"flightNumber"`
	FlightDate   string   `json:"flightDate"`
	AircraftType string   `json:"aircraftType"`
	Seats        []string `json:"seats"`
	CreatedAt    int64    `json:"createdAt"`
}

// Aircraft is a master seat-layout record.
type Aircraft struct {
	ID          int64  `json:"-"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	RowStart    int    `json:"rowStart"`
	RowEnd      int    `json:"rowEnd"`
	SeatLetters string `json:"seatLetters"`
}
