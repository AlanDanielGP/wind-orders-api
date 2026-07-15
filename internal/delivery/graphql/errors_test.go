package graphql

import (
	"errors"
	"testing"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
)

func TestPublicErrorDoesNotExposeInternalDetails(t *testing.T) {
	t.Parallel()

	code, message := publicError(errors.New("password=secret SELECT * FROM users"))
	if code != "INTERNAL_ERROR" || message != "An internal error occurred." {
		t.Fatalf("publicError(internal) = %q, %q", code, message)
	}
}

func TestPublicErrorMapsWrappedDomainError(t *testing.T) {
	t.Parallel()

	code, _ := publicError(errors.Join(errors.New("repository"), domain.ErrInsufficientStock))
	if code != "INSUFFICIENT_STOCK" {
		t.Fatalf("publicError(stock) code = %q", code)
	}
}
