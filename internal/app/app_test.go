package app

import (
	"testing"

	"github.com/tamjid/apply/internal/config"
)

func TestNew(t *testing.T) {
	cfg := &config.Config{Env: "test"}
	app := New(cfg)
	if app == nil {
		t.Fatal("expected app")
	}
	if app.Config != cfg {
		t.Fatal("expected config to be assigned")
	}
}
