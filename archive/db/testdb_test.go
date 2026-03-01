package db

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/docker/go-connections/nat"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	testDBUser     = "apply"
	testDBPassword = "apply"
	testDBName     = "apply_test"
)

var testDBURL string

func TestMain(m *testing.M) {
	ctx := context.Background()
	url, terminate, err := startPostgresContainer(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db tests: failed to start postgres container: %v\n", err)
		os.Exit(1)
	}
	testDBURL = url

	code := m.Run()

	if terminate != nil {
		if err := terminate(); err != nil {
			fmt.Fprintf(os.Stderr, "db tests: failed to stop postgres container: %v\n", err)
		}
	}

	os.Exit(code)
}

func startPostgresContainer(ctx context.Context) (string, func() error, error) {
	const listenPort = "5432/tcp"
	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{listenPort},
		Env: map[string]string{
			"POSTGRES_USER":     testDBUser,
			"POSTGRES_PASSWORD": testDBPassword,
			"POSTGRES_DB":       testDBName,
		},
		WaitingFor: wait.ForAll(
			wait.ForListeningPort(listenPort),
			wait.ForSQL(nat.Port(listenPort), "pgx", func(host string, port nat.Port) string {
				return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
					testDBUser, testDBPassword, host, port.Port(), testDBName)
			}).WithStartupTimeout(60*time.Second),
		),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return "", nil, err
	}

	host, err := container.Host(ctx)
	if err != nil {
		_ = container.Terminate(ctx)
		return "", nil, err
	}
	port, err := container.MappedPort(ctx, listenPort)
	if err != nil {
		_ = container.Terminate(ctx)
		return "", nil, err
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		testDBUser, testDBPassword, host, port.Port(), testDBName)

	terminate := func() error {
		return container.Terminate(context.Background())
	}

	return dsn, terminate, nil
}
