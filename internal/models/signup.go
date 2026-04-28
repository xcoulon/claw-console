package models

// ClawRequest represents the incoming Claw configuration request
type ClawRequest struct {
	APIKey string `json:"apiKey"`
}

// ClawResponse represents a successful Claw configuration response
type ClawResponse struct {
	SignupID string `json:"signupId"`
	Message  string `json:"message"`
	Status   string `json:"status"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error  string `json:"error"`
	Status string `json:"status"`
}

// StatusResponse represents the response for Claw configuration status queries
type StatusResponse struct {
	SignupID string `json:"signupId"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	URL      string `json:"url,omitempty"` // Claw instance URL, only included when available
}
