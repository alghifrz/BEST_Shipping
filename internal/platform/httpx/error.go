package httpx

import "net/http"

// APIError is the JSON error envelope returned to clients.
type APIError struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody holds a machine-readable code (English) and a user message (Indonesian).
type ErrorBody struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []string `json:"details,omitempty"`
}

// WriteError writes a JSON error response with the standard envelope.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, APIError{Error: ErrorBody{Code: code, Message: message}})
}

// WriteErrorDetails writes a JSON error with optional detail lines (e.g. RH warnings).
func WriteErrorDetails(w http.ResponseWriter, status int, code, message string, details []string) {
	WriteJSON(w, status, APIError{Error: ErrorBody{Code: code, Message: message, Details: details}})
}
