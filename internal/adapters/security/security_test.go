package security

import (
	"errors"
	"testing"
	"time"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

func TestBcryptHasher(t *testing.T) {
	t.Parallel()

	hasher, err := NewBcryptHasher(4)
	if err != nil {
		t.Fatalf("NewBcryptHasher() error = %v", err)
	}
	hash, err := hasher.Hash("secure-pass")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if hash == "secure-pass" {
		t.Fatal("Hash() returned plaintext password")
	}
	if err := hasher.Compare(hash, "secure-pass"); err != nil {
		t.Fatalf("Compare(valid) error = %v", err)
	}
	if err := hasher.Compare(hash, "wrong-pass"); err == nil {
		t.Fatal("Compare(invalid) error = nil")
	}
}

func TestJWTServiceIssueVerifyAndExpiration(t *testing.T) {
	t.Parallel()

	currentTime := time.Date(2026, time.July, 14, 18, 0, 0, 0, time.UTC)
	service, err := NewJWTService(
		"test-secret-with-at-least-32-characters",
		"wind-orders-test",
		time.Hour,
		func() time.Time { return currentTime },
	)
	if err != nil {
		t.Fatalf("NewJWTService() error = %v", err)
	}
	userID := uuid.New()
	token, expiresAt, err := service.Issue(userID)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if !expiresAt.Equal(currentTime.Add(time.Hour)) {
		t.Fatalf("Issue() expiration = %v", expiresAt)
	}
	identity, err := service.Verify(token)
	if err != nil || identity.UserID != userID {
		t.Fatalf("Verify() = %+v, %v", identity, err)
	}

	currentTime = currentTime.Add(2 * time.Hour)
	if _, err := service.Verify(token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Verify(expired) error = %v, want ErrUnauthorized", err)
	}
}
