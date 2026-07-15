package dataloader

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

type userRepositoryStub struct {
	users      map[uuid.UUID]*domain.User
	batchCalls int
	batchKeys  []uuid.UUID
	mutex      sync.Mutex
}

func (r *userRepositoryStub) Create(context.Context, domain.User) error {
	return errors.New("not used")
}
func (r *userRepositoryStub) FindByEmail(context.Context, string) (*domain.User, error) {
	return nil, errors.New("not used")
}
func (r *userRepositoryStub) FindByID(context.Context, uuid.UUID) (*domain.User, error) {
	return nil, errors.New("not used")
}
func (r *userRepositoryStub) FindByIDs(
	_ context.Context,
	keys []uuid.UUID,
) (map[uuid.UUID]*domain.User, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.batchCalls++
	r.batchKeys = append([]uuid.UUID(nil), keys...)
	return r.users, nil
}

type productRepositoryStub struct {
	products map[uuid.UUID]*domain.Product
}

func (r productRepositoryStub) FindByID(context.Context, uuid.UUID) (*domain.Product, error) {
	return nil, errors.New("not used")
}
func (r productRepositoryStub) FindByIDs(
	_ context.Context,
	_ []uuid.UUID,
) (map[uuid.UUID]*domain.Product, error) {
	return r.products, nil
}
func (r productRepositoryStub) List(
	context.Context,
	domain.ProductFilter,
	domain.Pagination,
) (domain.ProductPage, error) {
	return domain.ProductPage{}, errors.New("not used")
}

func TestUserLoaderBatchesAndPreservesKeyOrder(t *testing.T) {
	t.Parallel()

	firstID := uuid.New()
	secondID := uuid.New()
	repository := &userRepositoryStub{users: map[uuid.UUID]*domain.User{
		firstID:  {ID: firstID, Email: "first@example.com"},
		secondID: {ID: secondID, Email: "second@example.com"},
	}}
	loaders := New(repository, productRepositoryStub{})
	ctx := context.Background()
	secondThunk := loaders.Users.Load(ctx, secondID)
	firstThunk := loaders.Users.Load(ctx, firstID)

	second, err := secondThunk()
	if err != nil || second.ID != secondID {
		t.Fatalf("second Load() = %+v, %v", second, err)
	}
	first, err := firstThunk()
	if err != nil || first.ID != firstID {
		t.Fatalf("first Load() = %+v, %v", first, err)
	}
	if repository.batchCalls != 1 {
		t.Fatalf("FindByIDs() calls = %d, want 1", repository.batchCalls)
	}
	if len(repository.batchKeys) != 2 || repository.batchKeys[0] != secondID || repository.batchKeys[1] != firstID {
		t.Fatalf("FindByIDs() keys = %v", repository.batchKeys)
	}
}

func TestProductLoaderReturnsTypedErrorForMissingID(t *testing.T) {
	t.Parallel()

	loaders := New(&userRepositoryStub{}, productRepositoryStub{products: map[uuid.UUID]*domain.Product{}})
	_, err := loaders.Products.Load(context.Background(), uuid.New())()
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Fatalf("Load(missing product) error = %v, want ErrProductNotFound", err)
	}
}

func TestMiddlewareCreatesRequestScopedLoaders(t *testing.T) {
	t.Parallel()

	var seen []*Loaders
	handler := Middleware(&userRepositoryStub{}, productRepositoryStub{})(http.HandlerFunc(
		func(response http.ResponseWriter, request *http.Request) {
			loaders, err := FromContext(request.Context())
			if err != nil {
				t.Fatalf("FromContext() error = %v", err)
			}
			seen = append(seen, loaders)
			response.WriteHeader(http.StatusNoContent)
		},
	))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/query", nil))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/query", nil))
	if len(seen) != 2 || seen[0] == seen[1] {
		t.Fatalf("request loaders were shared: %v", seen)
	}
}
