package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func startMiniredis(t *testing.T) *miniredis.Miniredis {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("starting miniredis: %v", err)
	}
	t.Cleanup(mr.Close)
	return mr
}

func TestNewClient_ConnectsToMiniredis(t *testing.T) {
	mr := startMiniredis(t)
	client, err := NewClient("redis://" + mr.Addr())
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}
	defer func() { _ = client.Close() }()
}

func TestPing_ReturnsNilOnHealthy(t *testing.T) {
	mr := startMiniredis(t)
	client, err := NewClient("redis://" + mr.Addr())
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}
	defer func() { _ = client.Close() }()

	if err := Ping(context.Background(), client); err != nil {
		t.Errorf("Ping() error: %v", err)
	}
}

func TestBasicGetSet(t *testing.T) {
	mr := startMiniredis(t)
	client, err := NewClient("redis://" + mr.Addr())
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()

	if err := client.Set(ctx, "test-key", "test-value", 10*time.Second).Err(); err != nil {
		t.Fatalf("Set() error: %v", err)
	}

	val, err := client.Get(ctx, "test-key").Result()
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if val != "test-value" {
		t.Errorf("Get() = %q, want %q", val, "test-value")
	}
}
