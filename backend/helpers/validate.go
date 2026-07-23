package helpers

import (
	"fmt"
	"strings"
	"time"

	"voucher-backend/types"
)

// dateLayout is the calendar-date format stored in flight_date. It is timezone
// agnostic on purpose: an epoch would break dedup across timezones.
const dateLayout = "2006-01-02"

// ValidateCheckRequest reports the first problem with a /api/check payload.
func ValidateCheckRequest(r types.CheckRequest) error {
	if err := requireField("flightNumber", r.FlightNumber); err != nil {
		return err
	}
	return validateDate(r.Date)
}

// ValidateGenerateRequest reports the first problem with a /api/generate payload.
// Aircraft existence is checked against the master table by the caller, since it
// needs the database.
func ValidateGenerateRequest(r types.GenerateRequest) error {
	fields := []struct {
		name  string
		value string
	}{
		{"name", r.Name},
		{"id", r.ID},
		{"flightNumber", r.FlightNumber},
		{"aircraft", r.Aircraft},
	}

	for _, f := range fields {
		if err := requireField(f.name, f.value); err != nil {
			return err
		}
	}

	return validateDate(r.Date)
}

func requireField(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", name)
	}
	return nil
}

func validateDate(value string) error {
	if err := requireField("date", value); err != nil {
		return err
	}
	if _, err := time.Parse(dateLayout, value); err != nil {
		return fmt.Errorf("date must be in YYYY-MM-DD format")
	}
	return nil
}
