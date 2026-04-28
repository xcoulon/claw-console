package models

// SignupRequest represents the incoming signup request
type SignupRequest struct {
	APIKey    string `json:"apiKey"`
	Namespace string `json:"namespace"`
}

// SignupResponse represents a successful signup response
type SignupResponse struct {
	SignupID string `json:"signupId"`
	Message  string `json:"message"`
	Status   string `json:"status"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error  string `json:"error"`
	Status string `json:"status"`
}

// StatusResponse represents the response for signup status queries
type StatusResponse struct {
	SignupID string `json:"signupId"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	URL      string `json:"url,omitempty"` // Claw instance URL, only included when available
}
