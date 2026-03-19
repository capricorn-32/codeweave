package infrastructure

import (
	"testing"
	"time"
)

func TestJWTTokenManagerGenerateAndValidate(t *testing.T) {
	mgr := NewJWTTokenManager("test-secret")

	tok, err := mgr.GenerateToken("user-123", time.Minute)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	uid, err := mgr.ValidateToken(tok)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if uid != "user-123" {
		t.Fatalf("got user id %s, want user-123", uid)
	}
}

func TestJWTTokenManagerValidateInvalidToken(t *testing.T) {
	mgr := NewJWTTokenManager("test-secret")
	if _, err := mgr.ValidateToken("bad-token"); err == nil {
		t.Fatalf("expected validation error for invalid token")
	}
}
