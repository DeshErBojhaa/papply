package main

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"
)

func TestRunWithoutDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	var buf bytes.Buffer
	prevOut := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	}()

	if err := run(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if !strings.Contains(buf.String(), "api: database disabled (DATABASE_URL not set)") {
		t.Fatalf("unexpected log output: %q", buf.String())
	}
}

func TestAPIPort(t *testing.T) {
	t.Setenv("PORT", "")
	if got := apiPort(); got != "8080" {
		t.Fatalf("expected default port 8080, got %q", got)
	}

	t.Setenv("PORT", "9090")
	if got := apiPort(); got != "9090" {
		t.Fatalf("expected port from env, got %q", got)
	}
}
