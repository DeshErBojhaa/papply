package limits

import "testing"

func TestConstants(t *testing.T) {
	if FreeDailyApplications != 2 {
		t.Fatalf("expected FreeDailyApplications 2, got %d", FreeDailyApplications)
	}
	if PaidDailyApplications != 10 {
		t.Fatalf("expected PaidDailyApplications 10, got %d", PaidDailyApplications)
	}
}

func TestNew(t *testing.T) {
	svc := New()
	if svc == nil {
		t.Fatal("expected service")
	}
}
