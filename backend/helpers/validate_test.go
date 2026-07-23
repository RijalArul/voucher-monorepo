package helpers

import (
	"testing"

	"voucher-backend/types"
)

func validCheckRequest() types.CheckRequest {
	return types.CheckRequest{FlightNumber: "GA102", Date: "2025-07-12"}
}

func validGenerateRequest() types.GenerateRequest {
	return types.GenerateRequest{
		Name:         "Sarah",
		ID:           "98123",
		FlightNumber: "ID102",
		Date:         "2025-07-12",
		Aircraft:     "Airbus 320",
	}
}

func TestValidateCheckRequest(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*types.CheckRequest)
		wantErr bool
	}{
		{"valid", func(*types.CheckRequest) {}, false},
		{"empty flight number", func(r *types.CheckRequest) { r.FlightNumber = "" }, true},
		{"blank flight number", func(r *types.CheckRequest) { r.FlightNumber = "   " }, true},
		{"empty date", func(r *types.CheckRequest) { r.Date = "" }, true},
		{"wrong date order", func(r *types.CheckRequest) { r.Date = "12-07-2025" }, true},
		{"not a date", func(r *types.CheckRequest) { r.Date = "tomorrow" }, true},
		{"impossible date", func(r *types.CheckRequest) { r.Date = "2025-13-45" }, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := validCheckRequest()
			tc.mutate(&req)

			err := ValidateCheckRequest(req)
			if tc.wantErr && err == nil {
				t.Fatalf("want error for %+v, got nil", req)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error for %+v: %v", req, err)
			}
		})
	}
}

func TestValidateGenerateRequest(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*types.GenerateRequest)
		wantErr bool
	}{
		{"valid", func(*types.GenerateRequest) {}, false},
		{"empty name", func(r *types.GenerateRequest) { r.Name = "" }, true},
		{"blank name", func(r *types.GenerateRequest) { r.Name = "  " }, true},
		{"empty id", func(r *types.GenerateRequest) { r.ID = "" }, true},
		{"empty flight number", func(r *types.GenerateRequest) { r.FlightNumber = "" }, true},
		{"empty aircraft", func(r *types.GenerateRequest) { r.Aircraft = "" }, true},
		{"empty date", func(r *types.GenerateRequest) { r.Date = "" }, true},
		{"malformed date", func(r *types.GenerateRequest) { r.Date = "2025/07/12" }, true},
		// Unknown aircraft codes are rejected against the master table by the
		// controller, not here, so a nonsense code is fine at this layer.
		{"unknown aircraft passes validation", func(r *types.GenerateRequest) { r.Aircraft = "Concorde" }, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := validGenerateRequest()
			tc.mutate(&req)

			err := ValidateGenerateRequest(req)
			if tc.wantErr && err == nil {
				t.Fatalf("want error for %+v, got nil", req)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error for %+v: %v", req, err)
			}
		})
	}
}
