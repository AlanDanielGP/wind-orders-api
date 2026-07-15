package domain

import (
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	MinPasswordLength = 8
	MaxPasswordLength = 72
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

type Identity struct {
	UserID uuid.UUID
}

func NormalizeEmail(value string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(value))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || !strings.Contains(email, "@") {
		return "", &ValidationError{Field: "email", Message: "must be a valid email address"}
	}
	if len(email) > 254 {
		return "", &ValidationError{Field: "email", Message: "must not exceed 254 characters"}
	}
	return email, nil
}

func ValidatePassword(password string) error {
	length := len([]byte(password))
	if length < MinPasswordLength {
		return &ValidationError{
			Field:   "password",
			Message: "must contain at least 8 characters",
		}
	}
	if length > MaxPasswordLength {
		return &ValidationError{
			Field:   "password",
			Message: "must not exceed 72 bytes",
		}
	}
	return nil
}
