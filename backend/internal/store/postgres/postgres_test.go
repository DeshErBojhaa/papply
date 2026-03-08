package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func startPostgres(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test (requires Docker)")
	}

	ctx := context.Background()

	container, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("apply_test"),
		tcpostgres.WithUsername("apply"),
		tcpostgres.WithPassword("apply"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("starting postgres container: %v", err)
	}
	t.Cleanup(func() {
		if err := container.Terminate(ctx); err != nil {
			t.Logf("terminating postgres container: %v", err)
		}
	})

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("getting connection string: %v", err)
	}
	return connStr
}

func TestNewPool_ConnectsSuccessfully(t *testing.T) {
	connStr := startPostgres(t)
	ctx := context.Background()

	pool, err := NewPool(ctx, connStr)
	if err != nil {
		t.Fatalf("NewPool() error: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Errorf("pool.Ping() error: %v", err)
	}
}

func TestMigrations_UpCreatesAllTables(t *testing.T) {
	connStr := startPostgres(t)
	ctx := context.Background()

	if err := RunMigrations(connStr); err != nil {
		t.Fatalf("RunMigrations() error: %v", err)
	}

	pool, err := NewPool(ctx, connStr)
	if err != nil {
		t.Fatalf("NewPool() error: %v", err)
	}
	defer pool.Close()

	expectedTables := []string{
		"users", "resumes", "jobs", "saved_jobs", "match_scores",
		"applications", "application_notes", "application_events",
		"audit_log", "match_notifications_sent",
		"verification_tokens", "oauth_accounts",
	}

	for _, table := range expectedTables {
		var exists bool
		err := pool.QueryRow(ctx,
			"SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)", table,
		).Scan(&exists)
		if err != nil {
			t.Errorf("checking table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("table %s does not exist after migration", table)
		}
	}
}

func TestMigrations_DownDropsAllTables(t *testing.T) {
	connStr := startPostgres(t)
	ctx := context.Background()

	if err := RunMigrations(connStr); err != nil {
		t.Fatalf("RunMigrations() error: %v", err)
	}
	if err := RollbackMigrations(connStr); err != nil {
		t.Fatalf("RollbackMigrations() error: %v", err)
	}

	pool, err := NewPool(ctx, connStr)
	if err != nil {
		t.Fatalf("NewPool() error: %v", err)
	}
	defer pool.Close()

	tables := []string{"users", "resumes", "jobs", "applications"}
	for _, table := range tables {
		var exists bool
		err := pool.QueryRow(ctx,
			"SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)", table,
		).Scan(&exists)
		if err != nil {
			t.Errorf("checking table %s: %v", table, err)
		}
		if exists {
			t.Errorf("table %s still exists after rollback", table)
		}
	}
}

func TestMigrations_UpDownUpIdempotent(t *testing.T) {
	connStr := startPostgres(t)

	if err := RunMigrations(connStr); err != nil {
		t.Fatalf("first Up: %v", err)
	}
	if err := RollbackMigrations(connStr); err != nil {
		t.Fatalf("Down: %v", err)
	}
	if err := RunMigrations(connStr); err != nil {
		t.Fatalf("second Up: %v", err)
	}
}
