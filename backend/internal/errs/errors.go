// Package errs provides typed domain errors with HTTP status code mapping.
package errs

import (
	"errors"
	"fmt"
	"net/http"
)

// DomainError represents a structured application error.
type DomainError struct {
	Code    string
	Message string
	Status  int
}

func (e *DomainError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return e.Code
}

// Sentinel domain errors.
var (
	ErrNotFound      = &DomainError{Code: "not_found", Status: http.StatusNotFound}
	ErrValidation    = &DomainError{Code: "validation", Status: http.StatusBadRequest}
	ErrUnauthorized  = &DomainError{Code: "unauthorized", Status: http.StatusUnauthorized}
	ErrForbidden     = &DomainError{Code: "forbidden", Status: http.StatusForbidden}
	ErrConflict      = &DomainError{Code: "conflict", Status: http.StatusConflict}
	ErrLimitExceeded = &DomainError{Code: "limit_exceeded", Status: http.StatusTooManyRequests}
	ErrUnavailable   = &DomainError{Code: "unavailable", Status: http.StatusServiceUnavailable}
	ErrTimeout       = &DomainError{Code: "timeout", Status: http.StatusGatewayTimeout}
)

// NewNotFound creates a not_found error with a formatted message.
func NewNotFound(format string, args ...any) error {
	return &DomainError{Code: ErrNotFound.Code, Message: fmt.Sprintf(format, args...), Status: ErrNotFound.Status}
}

// NewValidation creates a validation error with a formatted message.
func NewValidation(format string, args ...any) error {
	return &DomainError{Code: ErrValidation.Code, Message: fmt.Sprintf(format, args...), Status: ErrValidation.Status}
}

// NewForbidden creates a forbidden error with a formatted message.
func NewForbidden(format string, args ...any) error {
	return &DomainError{Code: ErrForbidden.Code, Message: fmt.Sprintf(format, args...), Status: ErrForbidden.Status}
}

// NewUnauthorized creates an unauthorized error with a formatted message.
func NewUnauthorized(format string, args ...any) error {
	return &DomainError{Code: ErrUnauthorized.Code, Message: fmt.Sprintf(format, args...), Status: ErrUnauthorized.Status}
}

// NewConflict creates a conflict error with a formatted message.
func NewConflict(format string, args ...any) error {
	return &DomainError{Code: ErrConflict.Code, Message: fmt.Sprintf(format, args...), Status: ErrConflict.Status}
}

// HTTPStatus extracts the HTTP status code from an error chain.
// Returns 500 if no DomainError is found.
func HTTPStatus(err error) int {
	var de *DomainError
	if errors.As(err, &de) {
		return de.Status
	}
	return http.StatusInternalServerError
}
