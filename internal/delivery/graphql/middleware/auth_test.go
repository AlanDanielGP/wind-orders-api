package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

type tokenServiceStub struct {
	identity domain.Identity
	err      error
}

func (s tokenServiceStub) Issue(uuid.UUID) (string, time.Time, error) {
	return "", time.Time{}, errors.New("not used")
}

func (s tokenServiceStub) Verify(string) (domain.Identity, error) {
	return s.identity, s.err
}

func TestAuthenticationStoresIdentityForValidBearerToken(t *testing.T) {
	t.Parallel()

	want := domain.Identity{UserID: uuid.New()}
	handler := Authentication(tokenServiceStub{identity: want})(http.HandlerFunc(
		func(response http.ResponseWriter, request *http.Request) {
			got, err := IdentityFromContext(request.Context())
			if err != nil || got != want {
				t.Fatalf("IdentityFromContext() = %+v, %v", got, err)
			}
			response.WriteHeader(http.StatusNoContent)
		},
	))
	request := httptest.NewRequest(http.MethodPost, "/query", nil)
	request.Header.Set("Authorization", "Bearer valid-token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}

func TestAuthenticationAllowsPublicRequestWithoutToken(t *testing.T) {
	t.Parallel()

	called := false
	handler := Authentication(tokenServiceStub{})(http.HandlerFunc(
		func(response http.ResponseWriter, request *http.Request) {
			called = true
			if _, err := IdentityFromContext(request.Context()); !errors.Is(err, domain.ErrUnauthorized) {
				t.Fatalf("IdentityFromContext() error = %v, want ErrUnauthorized", err)
			}
			response.WriteHeader(http.StatusNoContent)
		},
	))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/query", nil))
	if !called {
		t.Fatal("public request did not reach next handler")
	}
}

func TestAuthenticationRejectsMalformedBearerHeader(t *testing.T) {
	t.Parallel()

	handler := Authentication(tokenServiceStub{})(http.HandlerFunc(
		func(http.ResponseWriter, *http.Request) { t.Fatal("invalid request reached next handler") },
	))
	request := httptest.NewRequest(http.MethodPost, "/query", nil)
	request.Header.Set("Authorization", "Basic invalid")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestIdentityFromContextRejectsMissingIdentity(t *testing.T) {
	t.Parallel()

	if _, err := IdentityFromContext(context.Background()); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("IdentityFromContext() error = %v, want ErrUnauthorized", err)
	}
}
