package errs

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestSentinelErrorString(t *testing.T) {
	// Sentinels have no Message; Error() falls back to Code.
	if got := ErrNotFound.Error(); got != "not_found" {
		t.Errorf("ErrNotFound.Error() = %q, want %q", got, "not_found")
	}
}

func TestConstructorCarriesMessage(t *testing.T) {
	err := NewNotFound("user %s not found", "abc123")
	if got := err.Error(); got != "user abc123 not found" {
		t.Errorf("Error() = %q, want %q", got, "user abc123 not found")
	}
	if err.Code != "not_found" {
		t.Errorf("Code = %q, want not_found", err.Code)
	}
	if err.Status != http.StatusNotFound {
		t.Errorf("Status = %d, want 404", err.Status)
	}
}

func TestIsMatchesByCode(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		sentinel error
		want     bool
	}{
		{"constructed matches sentinel", NewNotFound("x"), ErrNotFound, true},
		{"different codes don't match", NewValidation("x"), ErrNotFound, false},
		{"sentinel matches itself", ErrConflict, ErrConflict, true},
		{"survives fmt.Errorf wrap", fmt.Errorf("ctx: %w", NewForbidden("nope")), ErrForbidden, true},
		{"non-domain error doesn't match", io.EOF, ErrNotFound, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, tt.sentinel); got != tt.want {
				t.Errorf("errors.Is(%v, %v) = %v, want %v", tt.err, tt.sentinel, got, tt.want)
			}
		})
	}
}

func TestWithCauseDoesNotMutateSentinel(t *testing.T) {
	underlying := errors.New("connection refused")
	wrapped := ErrUnavailable.WithCause(underlying)

	if ErrUnavailable.cause != nil {
		t.Fatal("sentinel was mutated — WithCause must return a copy")
	}
	if !errors.Is(wrapped, underlying) {
		t.Error("wrapped error should unwrap to underlying cause")
	}
	if !errors.Is(wrapped, ErrUnavailable) {
		t.Error("wrapped error should still match its sentinel")
	}
}

func TestWithCauseChainTraversal(t *testing.T) {
	// errs.NewX(...).WithCause(infraErr) → both domain and infra errors reachable
	infraErr := io.ErrUnexpectedEOF
	err := NewUnavailable("db down").WithCause(infraErr)

	if !errors.Is(err, ErrUnavailable) {
		t.Error("should match domain sentinel")
	}
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Error("should unwrap to infrastructure error")
	}
	if err.Error() != "db down" {
		t.Errorf("Error() = %q, want %q", err.Error(), "db down")
	}
}

func TestHTTPStatus(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"direct domain error", NewNotFound("x"), 404},
		{"validation", NewValidation("bad"), 400},
		{"forbidden", NewForbidden("no"), 403},
		{"conflict", NewConflict("dup"), 409},
		{"limit", NewLimitExceeded("slow down"), 429},
		{"unavailable", NewUnavailable("down"), 503},
		{"timeout", NewTimeout("slow"), 504},
		{"wrapped via fmt.Errorf", fmt.Errorf("handler: %w", NewConflict("dup")), 409},
		{"wrapped via WithCause", NewTimeout("slow").WithCause(io.EOF), 504},
		{"non-domain error → 500", io.EOF, 500},
		{"nil → 500", nil, 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HTTPStatus(tt.err); got != tt.want {
				t.Errorf("HTTPStatus(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}

func TestUnwrapNilWhenNoCause(t *testing.T) {
	if NewNotFound("x").Unwrap() != nil {
		t.Error("Unwrap should return nil when no cause was set")
	}
}
