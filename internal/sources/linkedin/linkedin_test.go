package linkedin

import (
	"context"
	"testing"

	"github.com/tamjid/apply/internal/ingest"
)

func TestClient(t *testing.T) {
	client := NewClient("key")
	if client.Name() != "linkedin" {
		t.Fatalf("unexpected name: %q", client.Name())
	}
	_, err := client.Fetch(context.Background())
	if err != ingest.ErrRequiresPartnerAPI {
		t.Fatalf("expected ErrRequiresPartnerAPI, got %v", err)
	}
}
