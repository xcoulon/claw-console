package models

// ClawRequest represents the incoming Claw configuration request
type ClawRequest struct {
	Namespace    string `json:"namespace"`
	InstanceName string `json:"instanceName"`
	APIKey       string `json:"apiKey"`
}

// ClawResponse represents a successful Claw configuration response
type ClawResponse struct {
	InstanceName string `json:"instanceName"`
	Message      string `json:"message"`
	Status       string `json:"status"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error  string `json:"error"`
	Status string `json:"status"`
}

// StatusResponse represents the response for Claw configuration status queries
type StatusResponse struct {
	InstanceName string `json:"instanceName"`
	Status       string `json:"status"`
	Message      string `json:"message"`
	URL          string `json:"url,omitempty"` // Claw instance URL, only included when available
}
