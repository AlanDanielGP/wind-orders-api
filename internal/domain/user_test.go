package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	t.Parallel()

	email, err := NormalizeEmail("  Buyer@Example.COM ")
	if err != nil {
		t.Fatalf("NormalizeEmail() error = %v", err)
	}
	if email != "buyer@example.com" {
		t.Fatalf("NormalizeEmail() = %q, want buyer@example.com", email)
	}

	_, err = NormalizeEmail("not-an-email")
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("NormalizeEmail() error = %v, want ErrInvalidInput", err)
	}
}

func TestValidatePassword(t *testing.T) {
	t.Parallel()

	if err := ValidatePassword("short"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("ValidatePassword(short) error = %v, want ErrInvalidInput", err)
	}
	if err := ValidatePassword(strings.Repeat("a", MaxPasswordLength+1)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("ValidatePassword(long) error = %v, want ErrInvalidInput", err)
	}
	if err := ValidatePassword("valid-pass"); err != nil {
		t.Fatalf("ValidatePassword(valid) error = %v", err)
	}
}
