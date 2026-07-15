package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
	FindByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*User, error)
}

type ProductRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*Product, error)
	FindByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*Product, error)
	List(ctx context.Context, filter ProductFilter, pagination Pagination) (ProductPage, error)
}

// OrderRepository owns the database transactions required to create and
// cancel orders. The use-case layer requests atomic business operations and
// never receives a database-specific transaction type.
type OrderRepository interface {
	CreateAtomic(ctx context.Context, userID uuid.UUID, items []OrderRequestItem) (*Order, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Order, error)
	ListByUser(ctx context.Context, userID uuid.UUID, pagination Pagination) (OrderPage, error)
	CancelAtomic(ctx context.Context, userID, orderID uuid.UUID) (*Order, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenService interface {
	Issue(userID uuid.UUID) (string, time.Time, error)
	Verify(token string) (Identity, error)
}
