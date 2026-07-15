package usecase

import (
	"context"
	"fmt"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

type OrderUseCase struct {
	orders domain.OrderRepository
}

func NewOrderUseCase(orders domain.OrderRepository) *OrderUseCase {
	return &OrderUseCase{orders: orders}
}

func (uc *OrderUseCase) Create(
	ctx context.Context,
	identity domain.Identity,
	items []domain.OrderRequestItem,
) (*domain.Order, error) {
	if err := requireIdentity(identity); err != nil {
		return nil, err
	}
	if err := domain.ValidateOrderRequest(items); err != nil {
		return nil, err
	}

	order, err := uc.orders.CreateAtomic(ctx, identity.UserID, items)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}
	return order, nil
}

func (uc *OrderUseCase) Get(
	ctx context.Context,
	identity domain.Identity,
	id uuid.UUID,
) (*domain.Order, error) {
	if err := requireIdentity(identity); err != nil {
		return nil, err
	}
	if id == uuid.Nil {
		return nil, &domain.ValidationError{Field: "id", Message: "must be a valid UUID"}
	}

	order, err := uc.orders.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find order: %w", err)
	}
	if order.UserID != identity.UserID {
		return nil, domain.ErrOrderNotOwned
	}
	return order, nil
}

func (uc *OrderUseCase) ListMine(
	ctx context.Context,
	identity domain.Identity,
	page, pageSize int,
) (domain.OrderPage, error) {
	if err := requireIdentity(identity); err != nil {
		return domain.OrderPage{}, err
	}
	pagination, err := domain.NewPagination(page, pageSize)
	if err != nil {
		return domain.OrderPage{}, err
	}

	result, err := uc.orders.ListByUser(ctx, identity.UserID, pagination)
	if err != nil {
		return domain.OrderPage{}, fmt.Errorf("list orders: %w", err)
	}
	return result, nil
}

func (uc *OrderUseCase) Cancel(
	ctx context.Context,
	identity domain.Identity,
	id uuid.UUID,
) (*domain.Order, error) {
	if err := requireIdentity(identity); err != nil {
		return nil, err
	}
	if id == uuid.Nil {
		return nil, &domain.ValidationError{Field: "id", Message: "must be a valid UUID"}
	}

	order, err := uc.orders.CancelAtomic(ctx, identity.UserID, id)
	if err != nil {
		return nil, fmt.Errorf("cancel order: %w", err)
	}
	return order, nil
}
