package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

func newTestRedis(t *testing.T) *goredis.Client {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("starting miniredis: %v", err)
	}
	t.Cleanup(mr.Close)
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestHealthz_Returns200(t *testing.T) {
	flag := &atomic.Bool{}
	h := NewHealthHandler(nil, nil, flag)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.Healthz(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body["ok"] != true {
		t.Errorf("ok = %v, want true", body["ok"])
	}
	if body["version"] != "0.1.0" {
		t.Errorf("version = %v, want 0.1.0", body["version"])
	}
}

func TestReadyz_Returns503WhenShutdownFlagSet(t *testing.T) {
	flag := &atomic.Bool{}
	flag.Store(true)
	h := NewHealthHandler(nil, nil, flag)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	h.Readyz(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestReadyz_Returns200WhenAllChecksPass(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// Use miniredis for Redis
	redisClient := newTestRedis(t)

	// We need a real PG pool for this test — skip if not available
	pgPool := newTestPGPool(t)
	if pgPool == nil {
		t.Skip("no postgres available")
	}
	defer pgPool.Close()

	flag := &atomic.Bool{}
	h := NewHealthHandler(pgPool, redisClient, flag)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	h.Readyz(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body["status"] != "ready" {
		t.Errorf("status = %v, want ready", body["status"])
	}
}

func TestReadyz_Returns503WhenRedisDown(t *testing.T) {
	// Redis client pointing to a closed server
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("starting miniredis: %v", err)
	}
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	defer func() { _ = client.Close() }()
	mr.Close() // close before check

	// We still need a working PG pool — skip if not available
	pgPool := newTestPGPool(t)
	if pgPool == nil {
		t.Skip("no postgres available")
	}
	defer pgPool.Close()

	flag := &atomic.Bool{}
	h := NewHealthHandler(pgPool, client, flag)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	h.Readyz(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

// newTestPGPool tries to connect to a local Postgres. Returns nil if unavailable.
func newTestPGPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, "postgres://apply:apply@localhost:5432/apply?sslmode=disable")
	if err != nil {
		return nil
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil
	}
	return pool
}
