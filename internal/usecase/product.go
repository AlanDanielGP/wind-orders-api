package usecase

import (
	"context"
	"fmt"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

type ProductUseCase struct {
	products domain.ProductRepository
}

func NewProductUseCase(products domain.ProductRepository) *ProductUseCase {
	return &ProductUseCase{products: products}
}

func (uc *ProductUseCase) Get(
	ctx context.Context,
	identity domain.Identity,
	id uuid.UUID,
) (*domain.Product, error) {
	if err := requireIdentity(identity); err != nil {
		return nil, err
	}
	if id == uuid.Nil {
		return nil, &domain.ValidationError{Field: "id", Message: "must be a valid UUID"}
	}

	product, err := uc.products.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}
	return product, nil
}

func (uc *ProductUseCase) List(
	ctx context.Context,
	identity domain.Identity,
	filter domain.ProductFilter,
	page, pageSize int,
) (domain.ProductPage, error) {
	if err := requireIdentity(identity); err != nil {
		return domain.ProductPage{}, err
	}
	if err := filter.Validate(); err != nil {
		return domain.ProductPage{}, err
	}
	pagination, err := domain.NewPagination(page, pageSize)
	if err != nil {
		return domain.ProductPage{}, err
	}

	result, err := uc.products.List(ctx, filter, pagination)
	if err != nil {
		return domain.ProductPage{}, fmt.Errorf("list products: %w", err)
	}
	return result, nil
}

func requireIdentity(identity domain.Identity) error {
	if identity.UserID == uuid.Nil {
		return domain.ErrUnauthorized
	}
	return nil
}
