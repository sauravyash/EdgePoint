package util

import (
	"testing"

	"github.com/google/uuid"
)

func TestAPIKeyTokenRoundTrip(t *testing.T) {
	id := uuid.New()
	tok := APIKeyToken(id, "abc123")
	pid, secret, err := ParseAPIKeyToken(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if pid != id {
		t.Fatalf("id mismatch")
	}
	if secret != "abc123" {
		t.Fatalf("secret mismatch")
	}
}

func TestParseAPIKeyTokenInvalid(t *testing.T) {
	if _, _, err := ParseAPIKeyToken("bad-token"); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := ParseAPIKeyToken("not-a-uuid.secret"); err == nil {
		t.Fatal("expected uuid parse error")
	}
}