package types

// CheckResponse is the reply for POST /api/check.
type CheckResponse struct {
	Exists bool `json:"exists"`
}

// GenerateResponse is the reply for POST /api/generate.
type GenerateResponse struct {
	Success bool     `json:"success"`
	Seats   []string `json:"seats"`
}

// ErrorResponse is the shared error envelope.
type ErrorResponse struct {
	Error string `json:"error"`
}
