package auth

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestValidateUsername(t *testing.T) {
	valid := []string{"learner_1", "Abcd", strings.Repeat("a", 32)}
	for _, value := range valid {
		if err := validateUsername(value); err != nil {
			t.Fatalf("validateUsername(%q) returned %v", value, err)
		}
	}

	invalid := []string{"abc", "bad-name", "名字", strings.Repeat("a", 33)}
	for _, value := range invalid {
		if err := validateUsername(value); err == nil {
			t.Fatalf("validateUsername(%q) unexpectedly passed", value)
		}
	}
}

func TestHashPasswordUsesBcrypt(t *testing.T) {
	hash, err := hashPassword("secret123")
	if err != nil {
		t.Fatalf("hashPassword returned %v", err)
	}
	if hash == "secret123" {
		t.Fatal("password was stored in plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("secret123")); err != nil {
		t.Fatalf("hash is not a bcrypt password: %v", err)
	}
}

func TestValidatePassword(t *testing.T) {
	if err := validatePassword("1234567"); err == nil {
		t.Fatal("seven-character password unexpectedly passed")
	}
	if err := validatePassword(strings.Repeat("a", 73)); err == nil {
		t.Fatal("73-character password unexpectedly passed")
	}
	if err := validatePassword("12345678"); err != nil {
		t.Fatalf("valid password returned %v", err)
	}
}
