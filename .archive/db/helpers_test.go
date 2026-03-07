package db

import "testing"

func TestParseDatabaseURL(t *testing.T) {
	_, _, _, err := parseDatabaseURL("")
	if err == nil {
		t.Fatal("expected error for empty database url")
	}

	dialect, driver, dsn, err := parseDatabaseURL("postgres://user:pass@localhost:5432/apply_test?sslmode=disable")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dialect != DialectPostgres {
		t.Fatalf("expected postgres dialect, got %q", dialect)
	}
	if driver != "pgx" {
		t.Fatalf("expected pgx driver, got %q", driver)
	}
	if dsn == "" {
		t.Fatal("expected dsn to be set")
	}

	_, _, _, err = parseDatabaseURL("mysql://user:pass@localhost:3306/apply")
	if err == nil {
		t.Fatal("expected error for unsupported scheme")
	}
}

func TestEncodeDecodeHelpers(t *testing.T) {
	rawSlice, err := encodeStringSlice(nil)
	if err != nil {
		t.Fatalf("encode slice: %v", err)
	}
	outSlice, err := decodeStringSlice(rawSlice)
	if err != nil {
		t.Fatalf("decode slice: %v", err)
	}
	if len(outSlice) != 0 {
		t.Fatalf("expected empty slice, got %v", outSlice)
	}

	rawMap, err := encodeStringMap(nil)
	if err != nil {
		t.Fatalf("encode map: %v", err)
	}
	outMap, err := decodeStringMap(rawMap)
	if err != nil {
		t.Fatalf("decode map: %v", err)
	}
	if len(outMap) != 0 {
		t.Fatalf("expected empty map, got %v", outMap)
	}
}
