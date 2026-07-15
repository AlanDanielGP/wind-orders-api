package graphql

import (
	"context"
	"errors"

	"github.com/99designs/gqlgen/graphql"
	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func ErrorPresenter(ctx context.Context, err error) *gqlerror.Error {
	presented := graphql.DefaultErrorPresenter(ctx, err)
	code, message := publicError(err)
	presented.Message = message
	presented.Extensions = map[string]any{
		"code":    code,
		"message": message,
	}
	return presented
}

func publicError(err error) (string, string) {
	var validationError *domain.ValidationError
	if errors.As(err, &validationError) {
		return "INVALID_INPUT", validationError.Error()
	}

	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		return "UNAUTHORIZED", "Authentication is required."
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		return "EMAIL_ALREADY_EXISTS", "An account with this email already exists."
	case errors.Is(err, domain.ErrInvalidCredentials):
		return "INVALID_CREDENTIALS", "Email or password is incorrect."
	case errors.Is(err, domain.ErrUserNotFound):
		return "USER_NOT_FOUND", "User was not found."
	case errors.Is(err, domain.ErrProductNotFound):
		return "PRODUCT_NOT_FOUND", "Product was not found."
	case errors.Is(err, domain.ErrInsufficientStock):
		return "INSUFFICIENT_STOCK", "There is not enough stock for this order."
	case errors.Is(err, domain.ErrOrderNotFound):
		return "ORDER_NOT_FOUND", "Order was not found."
	case errors.Is(err, domain.ErrOrderNotOwned):
		return "ORDER_NOT_OWNED", "This order does not belong to the authenticated user."
	case errors.Is(err, domain.ErrOrderNotPending):
		return "ORDER_NOT_PENDING", "Only pending orders can be cancelled."
	case errors.Is(err, domain.ErrInvalidInput):
		return "INVALID_INPUT", "The request contains invalid input."
	default:
		return "INTERNAL_ERROR", "An internal error occurred."
	}
}
