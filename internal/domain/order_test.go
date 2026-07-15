package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestValidateOrderRequestRejectsInvalidItems(t *testing.T) {
	t.Parallel()

	productID := uuid.New()
	tests := map[string][]OrderRequestItem{
		"empty":     nil,
		"zero qty":  {{ProductID: productID, Quantity: 0}},
		"nil id":    {{ProductID: uuid.Nil, Quantity: 1}},
		"duplicate": {{ProductID: productID, Quantity: 1}, {ProductID: productID, Quantity: 2}},
	}

	for name, items := range tests {
		items := items
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateOrderRequest(items); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ValidateOrderRequest() error = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestNewOrderCalculatesTotalAndPreservesUnitPrice(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.July, 14, 12, 0, 0, 0, time.FixedZone("test", -6*60*60))
	firstProduct := uuid.New()
	secondProduct := uuid.New()
	order, err := NewOrder(uuid.New(), []PricedOrderItem{
		{ProductID: firstProduct, Quantity: 2, UnitPriceCents: 1250},
		{ProductID: secondProduct, Quantity: 1, UnitPriceCents: 499},
	}, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}
	if order.TotalCents != 2999 {
		t.Fatalf("NewOrder() total = %d, want 2999", order.TotalCents)
	}
	if order.Items[0].UnitPriceCents != 1250 || order.Items[0].OrderID != order.ID {
		t.Fatalf("NewOrder() did not preserve item snapshot: %+v", order.Items[0])
	}
	if order.Status != OrderStatusPending {
		t.Fatalf("NewOrder() status = %s, want PENDING", order.Status)
	}
	if order.CreatedAt.Location() != time.UTC {
		t.Fatalf("NewOrder() createdAt location = %v, want UTC", order.CreatedAt.Location())
	}
}

func TestOrderCancelOnlyTransitionsPendingOnce(t *testing.T) {
	t.Parallel()

	order := &Order{Status: OrderStatusPending}
	when := time.Date(2026, time.July, 14, 18, 0, 0, 0, time.UTC)
	if err := order.Cancel(when); err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}
	if order.Status != OrderStatusCancelled || !order.UpdatedAt.Equal(when) {
		t.Fatalf("Cancel() order = %+v", order)
	}
	if err := order.Cancel(when.Add(time.Minute)); !errors.Is(err, ErrOrderNotPending) {
		t.Fatalf("second Cancel() error = %v, want ErrOrderNotPending", err)
	}
}
