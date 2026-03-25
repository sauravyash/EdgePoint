package auth

import (
	"testing"

	"github.com/google/uuid"
)

func TestAgentTokenRoundTrip(t *testing.T) {
	execID := uuid.New()
	secret, hash, err := NewAgentSecret()
	if err != nil {
		t.Fatalf("new secret: %v", err)
	}
	tok := AgentTokenPlain(execID, secret)
	id, parsed, err := ParseAgentToken(tok)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if id != execID {
		t.Fatalf("execution id mismatch")
	}
	if parsed != secret {
		t.Fatalf("secret mismatch")
	}
	if err := CheckSecret(hash, parsed); err != nil {
		t.Fatalf("hash mismatch: %v", err)
	}
}