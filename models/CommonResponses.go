package models

// ErrorResponse represents a generic error response for API calls.
// It is used by the Swagger annotations.
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid request body"`
}
