// Package handler provides HTTP handlers for the application.
package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

// HealthHandler provides liveness and readiness check endpoints.
type HealthHandler struct {
	pgPool       *pgxpool.Pool
	redisClient  *goredis.Client
	shutdownFlag *atomic.Bool
}

// NewHealthHandler creates a new health check handler.
func NewHealthHandler(pgPool *pgxpool.Pool, redisClient *goredis.Client, shutdownFlag *atomic.Bool) *HealthHandler {
	return &HealthHandler{
		pgPool:       pgPool,
		redisClient:  redisClient,
		shutdownFlag: shutdownFlag,
	}
}

// Healthz is a liveness probe — returns 200 if the process is alive.
func (h *HealthHandler) Healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"version": "0.1.0",
	})
}

// Readyz is a readiness probe — checks infrastructure connectivity.
func (h *HealthHandler) Readyz(w http.ResponseWriter, _ *http.Request) {
	if h.shutdownFlag.Load() {
		w.Header().Set("Content-Type", "application/json")
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "shutting_down",
		})
		return
	}

	checks := make(map[string]string)

	// Postgres check with dedicated 2s context
	pgCtx, pgCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer pgCancel()
	if err := h.pgPool.Ping(pgCtx); err != nil {
		checks["postgres"] = "failed"
	} else {
		checks["postgres"] = "ok"
	}

	// Redis check with dedicated 2s context
	redisCtx, redisCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer redisCancel()
	if err := h.redisClient.Ping(redisCtx).Err(); err != nil {
		checks["redis"] = "failed"
	} else {
		checks["redis"] = "ok"
	}

	allOK := true
	for _, v := range checks {
		if v != "ok" {
			allOK = false
			break
		}
	}

	status := "ready"
	code := http.StatusOK
	if !allOK {
		status = "not_ready"
		code = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json")
	writeJSON(w, code, map[string]any{
		"status": status,
		"checks": checks,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
