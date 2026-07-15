package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

type fakeUserRepository struct {
	byID      map[uuid.UUID]domain.User
	byEmail   map[string]uuid.UUID
	createErr error
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{
		byID:    make(map[uuid.UUID]domain.User),
		byEmail: make(map[string]uuid.UUID),
	}
}

func (r *fakeUserRepository) Create(_ context.Context, user domain.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	if _, exists := r.byEmail[user.Email]; exists {
		return domain.ErrEmailAlreadyExists
	}
	r.byID[user.ID] = user
	r.byEmail[user.Email] = user.ID
	return nil
}

func (r *fakeUserRepository) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	id, exists := r.byEmail[email]
	if !exists {
		return nil, domain.ErrUserNotFound
	}
	user := r.byID[id]
	return &user, nil
}

func (r *fakeUserRepository) FindByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	user, exists := r.byID[id]
	if !exists {
		return nil, domain.ErrUserNotFound
	}
	return &user, nil
}

func (r *fakeUserRepository) FindByIDs(
	_ context.Context,
	ids []uuid.UUID,
) (map[uuid.UUID]*domain.User, error) {
	result := make(map[uuid.UUID]*domain.User, len(ids))
	for _, id := range ids {
		if user, exists := r.byID[id]; exists {
			copy := user
			result[id] = &copy
		}
	}
	return result, nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return "hashed:" + password, nil }

func (fakeHasher) Compare(hash, password string) error {
	if hash != "hashed:"+password {
		return errors.New("mismatch")
	}
	return nil
}

type fakeTokenService struct {
	expiresAt time.Time
}

func (s fakeTokenService) Issue(userID uuid.UUID) (string, time.Time, error) {
	return "token:" + userID.String(), s.expiresAt, nil
}

func (s fakeTokenService) Verify(token string) (domain.Identity, error) {
	return domain.Identity{}, errors.New("not used")
}

type fakeProductRepository struct {
	products       map[uuid.UUID]domain.Product
	listResult     domain.ProductPage
	lastFilter     domain.ProductFilter
	lastPagination domain.Pagination
}

func (r *fakeProductRepository) FindByID(_ context.Context, id uuid.UUID) (*domain.Product, error) {
	product, ok := r.products[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	return &product, nil
}

func (r *fakeProductRepository) FindByIDs(
	_ context.Context,
	ids []uuid.UUID,
) (map[uuid.UUID]*domain.Product, error) {
	result := make(map[uuid.UUID]*domain.Product, len(ids))
	for _, id := range ids {
		if product, exists := r.products[id]; exists {
			copy := product
			result[id] = &copy
		}
	}
	return result, nil
}

func (r *fakeProductRepository) List(
	_ context.Context,
	filter domain.ProductFilter,
	pagination domain.Pagination,
) (domain.ProductPage, error) {
	r.lastFilter = filter
	r.lastPagination = pagination
	return r.listResult, nil
}

type fakeOrderRepository struct {
	orders         map[uuid.UUID]domain.Order
	createResult   *domain.Order
	createErr      error
	cancelResult   *domain.Order
	cancelErr      error
	createCalls    int
	lastUserID     uuid.UUID
	lastItems      []domain.OrderRequestItem
	lastPagination domain.Pagination
	listResult     domain.OrderPage
}

func (r *fakeOrderRepository) CreateAtomic(
	_ context.Context,
	userID uuid.UUID,
	items []domain.OrderRequestItem,
) (*domain.Order, error) {
	r.createCalls++
	r.lastUserID = userID
	r.lastItems = items
	return r.createResult, r.createErr
}

func (r *fakeOrderRepository) FindByID(_ context.Context, id uuid.UUID) (*domain.Order, error) {
	order, exists := r.orders[id]
	if !exists {
		return nil, domain.ErrOrderNotFound
	}
	return &order, nil
}

func (r *fakeOrderRepository) ListByUser(
	_ context.Context,
	userID uuid.UUID,
	pagination domain.Pagination,
) (domain.OrderPage, error) {
	r.lastUserID = userID
	r.lastPagination = pagination
	return r.listResult, nil
}

func (r *fakeOrderRepository) CancelAtomic(
	_ context.Context,
	userID, _ uuid.UUID,
) (*domain.Order, error) {
	r.lastUserID = userID
	return r.cancelResult, r.cancelErr
}
