package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

type identityContextKey struct{}

func WithIdentity(ctx context.Context, identity domain.Identity) context.Context {
	return context.WithValue(ctx, identityContextKey{}, identity)
}

func IdentityFromContext(ctx context.Context) (domain.Identity, error) {
	identity, ok := ctx.Value(identityContextKey{}).(domain.Identity)
	if !ok || identity.UserID == uuid.Nil {
		return domain.Identity{}, domain.ErrUnauthorized
	}
	return identity, nil
}

// Authentication accepts requests without a token so register and login can
// remain public. Private use cases reject a context that has no identity.
func Authentication(tokens domain.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			header := strings.TrimSpace(request.Header.Get("Authorization"))
			if header == "" {
				next.ServeHTTP(response, request)
				return
			}

			parts := strings.Fields(header)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
				writeUnauthorized(response)
				return
			}
			identity, err := tokens.Verify(parts[1])
			if err != nil {
				writeUnauthorized(response)
				return
			}

			ctx := WithIdentity(request.Context(), identity)
			next.ServeHTTP(response, request.WithContext(ctx))
		})
	}
}

func writeUnauthorized(response http.ResponseWriter) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(response).Encode(map[string]any{
		"errors": []map[string]any{{
			"message": "Authentication is required.",
			"extensions": map[string]string{
				"code": "UNAUTHORIZED",
			},
		}},
	})
}
