// Package errs provides typed domain errors that carry HTTP status codes.
//
// Usage:
//
//	// Match by kind (Code-based, survives wrapping):
//	if errors.Is(err, errs.ErrNotFound) { ... }
//
//	// Construct with a message:
//	return errs.NewNotFound("user %s not found", userID)
//
//	// Wrap an underlying cause:
//	return errs.NewUnavailable("postgres unreachable").WithCause(pingErr)
//
//	// Map to HTTP response:
//	w.WriteHeader(errs.HTTPStatus(err))
package errs

import (
	"errors"
	"fmt"
	"net/http"
)

// DomainError is a typed error carrying a machine-readable Code and an HTTP Status.
// Equality for errors.Is is by Code, not by pointer, so sentinel matching works
// across wrapped chains and newly constructed instances.
type DomainError struct {
	Code    string
	Message string
	Status  int
	cause   error
}

// Sentinel errors for errors.Is comparison. Construct concrete instances with
// the NewX functions below; sentinels exist only as comparison targets.
var (
	ErrNotFound      = &DomainError{Code: "not_found", Status: http.StatusNotFound}
	ErrValidation    = &DomainError{Code: "validation", Status: http.StatusBadRequest}
	ErrForbidden     = &DomainError{Code: "forbidden", Status: http.StatusForbidden}
	ErrConflict      = &DomainError{Code: "conflict", Status: http.StatusConflict}
	ErrLimitExceeded = &DomainError{Code: "limit_exceeded", Status: http.StatusTooManyRequests}
	ErrUnavailable   = &DomainError{Code: "unavailable", Status: http.StatusServiceUnavailable}
	ErrTimeout       = &DomainError{Code: "timeout", Status: http.StatusGatewayTimeout}
)

func (e *DomainError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

// Is reports whether target is a *DomainError with the same Code.
// This makes errors.Is(NewNotFound("x"), ErrNotFound) == true.
func (e *DomainError) Is(target error) bool {
	t, ok := target.(*DomainError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// Unwrap returns the wrapped cause, enabling errors.Is/As traversal through
// both the domain error and its underlying infrastructure error.
func (e *DomainError) Unwrap() error {
	return e.cause
}

// WithCause returns a copy of e wrapping the given underlying error.
// The receiver is not mutated; sentinels remain safe to share.
func (e *DomainError) WithCause(cause error) *DomainError {
	return &DomainError{
		Code:    e.Code,
		Message: e.Message,
		Status:  e.Status,
		cause:   cause,
	}
}

func newFrom(sentinel *DomainError, format string, args ...any) *DomainError {
	return &DomainError{
		Code:    sentinel.Code,
		Status:  sentinel.Status,
		Message: fmt.Sprintf(format, args...),
	}
}

func NewNotFound(format string, args ...any) *DomainError {
	return newFrom(ErrNotFound, format, args...)
}

func NewValidation(format string, args ...any) *DomainError {
	return newFrom(ErrValidation, format, args...)
}

func NewForbidden(format string, args ...any) *DomainError {
	return newFrom(ErrForbidden, format, args...)
}

func NewConflict(format string, args ...any) *DomainError {
	return newFrom(ErrConflict, format, args...)
}

func NewLimitExceeded(format string, args ...any) *DomainError {
	return newFrom(ErrLimitExceeded, format, args...)
}

func NewUnavailable(format string, args ...any) *DomainError {
	return newFrom(ErrUnavailable, format, args...)
}

func NewTimeout(format string, args ...any) *DomainError {
	return newFrom(ErrTimeout, format, args...)
}

// HTTPStatus extracts the HTTP status code from err by walking the error chain
// for a *DomainError. Returns 500 if no domain error is found — unknown errors
// are treated as internal server errors.
func HTTPStatus(err error) int {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return domainErr.Status
	}
	return http.StatusInternalServerError
}
