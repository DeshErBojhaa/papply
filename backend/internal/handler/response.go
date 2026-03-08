package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/DeshErBojhaa/apply/backend/internal/errs"
)

// errBadJSON is returned when the request body cannot be decoded as JSON.
var errBadJSON = errs.NewValidation("invalid request body")

// respondJSON writes a JSON response with the given status code.
func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("respondJSON encode failed", "error", err)
	}
}

// respondError writes a JSON error response, extracting the status from domain errors.
func respondError(w http.ResponseWriter, err error) {
	status := errs.HTTPStatus(err)
	var de *errs.DomainError
	code := "internal"
	message := "An unexpected error occurred"

	// Try to unwrap a DomainError for structured code/message.
	if de2, ok := err.(*errs.DomainError); ok {
		de = de2
	}
	if de != nil {
		code = de.Code
		if de.Message != "" {
			message = de.Message
		}
	}

	respondJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
