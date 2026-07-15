package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

func TestOrderCreateDelegatesValidatedRequestToAtomicRepository(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	productID := uuid.New()
	expected := &domain.Order{ID: uuid.New(), UserID: userID, Status: domain.OrderStatusPending}
	repository := &fakeOrderRepository{createResult: expected}
	uc := NewOrderUseCase(repository)
	items := []domain.OrderRequestItem{{ProductID: productID, Quantity: 2}}

	order, err := uc.Create(context.Background(), domain.Identity{UserID: userID}, items)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if order != expected || repository.createCalls != 1 || repository.lastUserID != userID {
		t.Fatalf("Create() order = %+v, repository = %+v", order, repository)
	}
}

func TestOrderCreateRejectsInvalidItemsBeforeRepository(t *testing.T) {
	t.Parallel()

	repository := &fakeOrderRepository{}
	uc := NewOrderUseCase(repository)
	_, err := uc.Create(context.Background(), domain.Identity{UserID: uuid.New()}, nil)
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("Create() error = %v, want ErrInvalidInput", err)
	}
	if repository.createCalls != 0 {
		t.Fatalf("Create() repository calls = %d, want 0", repository.createCalls)
	}
}

func TestOrderGetRejectsForeignOrder(t *testing.T) {
	t.Parallel()

	orderID := uuid.New()
	repository := &fakeOrderRepository{orders: map[uuid.UUID]domain.Order{
		orderID: {ID: orderID, UserID: uuid.New()},
	}}
	uc := NewOrderUseCase(repository)

	_, err := uc.Get(context.Background(), domain.Identity{UserID: uuid.New()}, orderID)
	if !errors.Is(err, domain.ErrOrderNotOwned) {
		t.Fatalf("Get() error = %v, want ErrOrderNotOwned", err)
	}
}

func TestOrderCancelPropagatesTypedRepositoryErrors(t *testing.T) {
	t.Parallel()

	repository := &fakeOrderRepository{cancelErr: domain.ErrOrderNotPending}
	uc := NewOrderUseCase(repository)
	_, err := uc.Cancel(context.Background(), domain.Identity{UserID: uuid.New()}, uuid.New())
	if !errors.Is(err, domain.ErrOrderNotPending) {
		t.Fatalf("Cancel() error = %v, want ErrOrderNotPending", err)
	}
}
