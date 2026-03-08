package crypto

import (
	"strings"
	"testing"
)

const testKey = "0000000000000000000000000000000000000000000000000000000000000000"

func newTestEncryptor(t *testing.T) *EmailEncryptor {
	t.Helper()
	e, err := NewEmailEncryptor(testKey)
	if err != nil {
		t.Fatalf("NewEmailEncryptor: %v", err)
	}
	return e
}

func TestEncryptDecrypt_Roundtrip(t *testing.T) {
	e := newTestEncryptor(t)
	email := "user@example.com"

	ciphertext, err := e.Encrypt(email)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	got, err := e.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if got != email {
		t.Errorf("roundtrip = %q, want %q", got, email)
	}
}

func TestEncrypt_NonDeterministic(t *testing.T) {
	e := newTestEncryptor(t)
	email := "user@example.com"

	c1, _ := e.Encrypt(email)
	c2, _ := e.Encrypt(email)
	if c1 == c2 {
		t.Error("same email encrypted twice produced identical ciphertext (expected different nonces)")
	}
}

func TestHash_Deterministic(t *testing.T) {
	e := newTestEncryptor(t)
	email := "user@example.com"

	h1 := e.Hash(email)
	h2 := e.Hash(email)
	if h1 != h2 {
		t.Errorf("hash not deterministic: %q != %q", h1, h2)
	}
}

func TestHash_DifferentEmails(t *testing.T) {
	e := newTestEncryptor(t)

	h1 := e.Hash("alice@example.com")
	h2 := e.Hash("bob@example.com")
	if h1 == h2 {
		t.Error("different emails produced same hash")
	}
}

func TestNewEmailEncryptor_InvalidHex(t *testing.T) {
	_, err := NewEmailEncryptor("not-valid-hex")
	if err == nil {
		t.Error("expected error for invalid hex key, got nil")
	}
}

func TestNewEmailEncryptor_WrongLength(t *testing.T) {
	// 16 bytes = 32 hex chars — too short for AES-256
	_, err := NewEmailEncryptor("00000000000000000000000000000000")
	if err == nil {
		t.Error("expected error for 16-byte key, got nil")
	}
}

func TestDecrypt_TamperedCiphertext(t *testing.T) {
	e := newTestEncryptor(t)
	ct, _ := e.Encrypt("user@example.com")

	// Flip the last character
	tampered := ct[:len(ct)-1] + "X"
	_, err := e.Decrypt(tampered)
	if err == nil {
		t.Error("expected error decrypting tampered ciphertext, got nil")
	}
}

func TestEmailNormalization(t *testing.T) {
	e := newTestEncryptor(t)

	mixed := "User@Example.COM"
	lower := "user@example.com"

	hMixed := e.Hash(mixed)
	hLower := e.Hash(lower)
	if hMixed != hLower {
		t.Errorf("hash of mixed-case %q != hash of lower %q", mixed, lower)
	}

	ciphertext, _ := e.Encrypt(mixed)
	decrypted, err := e.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if decrypted != lower {
		t.Errorf("decrypt of mixed-case email = %q, want %q", decrypted, lower)
	}
}

func TestHash_NonEmpty(t *testing.T) {
	e := newTestEncryptor(t)
	h := e.Hash("user@example.com")
	if strings.TrimSpace(h) == "" {
		t.Error("hash is empty")
	}
}
