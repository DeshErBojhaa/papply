package main

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func TestMainLogsMessage(t *testing.T) {
	var buf bytes.Buffer
	prevOut := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	}()

	main()

	if !strings.Contains(buf.String(), "worker: not implemented") {
		t.Fatalf("unexpected log output: %q", buf.String())
	}
}
