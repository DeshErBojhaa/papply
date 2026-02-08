package httpapi

import (
	"net/http"
	"testing"
)

func TestNewServerHandler(t *testing.T) {
	srv := New()
	if srv == nil {
		t.Fatal("expected server")
	}
	h := srv.Handler()
	if h == nil {
		t.Fatal("expected handler")
	}
	if _, ok := h.(*http.ServeMux); !ok {
		t.Fatalf("expected *http.ServeMux, got %T", h)
	}
}
