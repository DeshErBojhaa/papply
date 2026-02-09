package compliance

import "testing"

func TestNew(t *testing.T) {
	svc := New()
	if svc == nil {
		t.Fatal("expected service")
	}
	if !svc.IsSourceApproved("remoteok") {
		t.Fatal("expected remoteok to be approved by default")
	}
	if svc.IsSourceApproved("custom") {
		t.Fatal("did not expect custom to be approved")
	}
}

func TestWithApprovedSources(t *testing.T) {
	svc := New(WithApprovedSources([]string{"custom", " RemoteOK "}))
	if !svc.IsSourceApproved("custom") {
		t.Fatal("expected custom source to be approved")
	}
	if !svc.IsSourceApproved("remoteok") {
		t.Fatal("expected remoteok source to be approved")
	}
	if svc.IsSourceApproved("lever") {
		t.Fatal("did not expect lever source to be approved")
	}
}

func TestFilterApprovedSourceNames(t *testing.T) {
	svc := New(WithApprovedSources([]string{"remoteok", "greenhouse"}))

	approved, blocked := svc.FilterApprovedSourceNames([]string{
		"remoteok",
		"REMOTEOK",
		"greenhouse",
		"custom",
		" custom ",
		"",
	})

	if len(approved) != 2 || approved[0] != "greenhouse" || approved[1] != "remoteok" {
		t.Fatalf("unexpected approved sources: %v", approved)
	}
	if len(blocked) != 1 || blocked[0] != "custom" {
		t.Fatalf("unexpected blocked sources: %v", blocked)
	}
}

func TestDefaultApprovedSources(t *testing.T) {
	sources := DefaultApprovedSources()
	if len(sources) == 0 {
		t.Fatal("expected default sources")
	}
	if sources[0] != "ashby" {
		t.Fatalf("expected sorted sources, got %v", sources)
	}
}
