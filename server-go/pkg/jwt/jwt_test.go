package jwt

import (
	"testing"
)

func TestGenerateAndParse(t *testing.T) {
	secret := "test-secret"
	userID := int64(42)

	token, err := GenerateToken(secret, userID)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("GenerateToken returned empty token")
	}

	claims, err := ParseToken(secret, token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.UserID != userID {
		t.Fatalf("expected UserID %d, got %d", userID, claims.UserID)
	}
}

func TestParseTokenInvalid(t *testing.T) {
	secret := "test-secret"
	_, err := ParseToken(secret, "invalid-token")
	if err == nil {
		t.Fatal("expected error for invalid token, got nil")
	}
}

func TestParseTokenWrongSecret(t *testing.T) {
	token, _ := GenerateToken("secret-a", 1)
	_, err := ParseToken("secret-b", token)
	if err == nil {
		t.Fatal("expected error for wrong secret, got nil")
	}
}