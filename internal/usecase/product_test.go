package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

func TestProductListValidatesAndForwardsFilterAndPagination(t *testing.T) {
	t.Parallel()

	product := domain.Product{ID: uuid.New(), Name: "Keyboard", PriceCents: 159900, Stock: 4}
	repository := &fakeProductRepository{listResult: domain.ProductPage{
		Items: []domain.Product{product}, TotalCount: 1, Page: 2, PageSize: 5,
	}}
	uc := NewProductUseCase(repository)
	identity := domain.Identity{UserID: uuid.New()}
	minPrice := domain.Money(10000)
	filter := domain.ProductFilter{Name: "key", MinPriceCents: &minPrice}

	result, err := uc.List(context.Background(), identity, filter, 2, 5)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if result.TotalCount != 1 || repository.lastPagination.Offset() != 5 || repository.lastFilter.Name != "key" {
		t.Fatalf("List() result = %+v, pagination = %+v, filter = %+v", result, repository.lastPagination, repository.lastFilter)
	}
}

func TestProductUseCaseRequiresIdentity(t *testing.T) {
	t.Parallel()

	uc := NewProductUseCase(&fakeProductRepository{})
	_, err := uc.List(context.Background(), domain.Identity{}, domain.ProductFilter{}, 1, 20)
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("List() error = %v, want ErrUnauthorized", err)
	}
}
