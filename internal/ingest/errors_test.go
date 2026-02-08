package ingest

import "testing"

func TestErrRequiresPartnerAPI(t *testing.T) {
	if ErrRequiresPartnerAPI == nil {
		t.Fatal("expected ErrRequiresPartnerAPI to be set")
	}
	if ErrRequiresPartnerAPI.Error() != "source requires partner api access" {
		t.Fatalf("unexpected error message: %v", ErrRequiresPartnerAPI)
	}
}
