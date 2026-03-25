package auth

import (
	"testing"

	"github.com/google/uuid"
)

func TestHashAndCheckSecret(t *testing.T) {
	h, err := HashSecret("secret")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if err := CheckSecret(h, "secret"); err != nil {
		t.Fatalf("check expected success: %v", err)
	}
	if err := CheckSecret(h, "wrong"); err == nil {
		t.Fatal("expected mismatch error")
	}
}

func TestNewAPIKeyTokenFormat(t *testing.T) {
	id := uuid.New()
	plain, prefix, hash, err := NewAPIKeyToken(id)
	if err != nil {
		t.Fatalf("new api key: %v", err)
	}
	if len(prefix) == 0 || len(hash) == 0 || len(plain) == 0 {
		t.Fatal("expected non-empty token parts")
	}
	pid, secret, err := ParseAgentToken(plain)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if pid != id {
		t.Fatalf("id mismatch: %s != %s", pid, id)
	}
	if err := CheckSecret(hash, secret); err != nil {
		t.Fatalf("secret mismatch: %v", err)
	}
}