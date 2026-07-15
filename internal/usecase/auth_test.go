package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
)

func TestAuthRegisterAndLogin(t *testing.T) {
	t.Parallel()

	repository := newFakeUserRepository()
	now := time.Date(2026, time.July, 14, 18, 0, 0, 0, time.UTC)
	expiresAt := now.Add(time.Hour)
	uc := NewAuthUseCase(repository, fakeHasher{}, fakeTokenService{expiresAt: expiresAt}, func() time.Time {
		return now
	})

	registered, err := uc.Register(context.Background(), " Buyer@Example.com ", "secure-pass")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if registered.User.Email != "buyer@example.com" || registered.User.PasswordHash == "secure-pass" {
		t.Fatalf("Register() user = %+v", registered.User)
	}
	if registered.Token == "" || !registered.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("Register() auth result = %+v", registered)
	}

	loggedIn, err := uc.Login(context.Background(), "buyer@example.com", "secure-pass")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if loggedIn.User.ID != registered.User.ID {
		t.Fatalf("Login() user ID = %s, want %s", loggedIn.User.ID, registered.User.ID)
	}
}

func TestAuthRejectsDuplicateAndInvalidCredentials(t *testing.T) {
	t.Parallel()

	repository := newFakeUserRepository()
	uc := NewAuthUseCase(repository, fakeHasher{}, fakeTokenService{}, time.Now)
	if _, err := uc.Register(context.Background(), "buyer@example.com", "secure-pass"); err != nil {
		t.Fatalf("first Register() error = %v", err)
	}
	if _, err := uc.Register(context.Background(), "BUYER@example.com", "secure-pass"); !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("duplicate Register() error = %v, want ErrEmailAlreadyExists", err)
	}
	if _, err := uc.Login(context.Background(), "buyer@example.com", "wrong-pass"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("Login(wrong password) error = %v, want ErrInvalidCredentials", err)
	}
	if _, err := uc.Login(context.Background(), "missing@example.com", "secure-pass"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("Login(missing user) error = %v, want ErrInvalidCredentials", err)
	}
}
