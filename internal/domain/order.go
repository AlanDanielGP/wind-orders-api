package domain

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "PENDING"
	OrderStatusConfirmed OrderStatus = "CONFIRMED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)

type Order struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Items      []OrderItem
	TotalCents Money
	Status     OrderStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type OrderItem struct {
	ID             uuid.UUID
	OrderID        uuid.UUID
	ProductID      uuid.UUID
	Quantity       int
	UnitPriceCents Money
}

type OrderRequestItem struct {
	ProductID uuid.UUID
	Quantity  int
}

type PricedOrderItem struct {
	ProductID      uuid.UUID
	Quantity       int
	UnitPriceCents Money
}

func ValidateOrderRequest(items []OrderRequestItem) error {
	if len(items) == 0 {
		return &ValidationError{Field: "items", Message: "must contain at least one item"}
	}

	seen := make(map[uuid.UUID]struct{}, len(items))
	for index, item := range items {
		field := fmt.Sprintf("items[%d]", index)
		if item.ProductID == uuid.Nil {
			return &ValidationError{Field: field + ".productId", Message: "must be a valid UUID"}
		}
		if item.Quantity <= 0 {
			return &ValidationError{Field: field + ".quantity", Message: "must be greater than zero"}
		}
		if _, exists := seen[item.ProductID]; exists {
			return &ValidationError{Field: field + ".productId", Message: "products must not be repeated"}
		}
		seen[item.ProductID] = struct{}{}
	}
	return nil
}

func NewOrder(userID uuid.UUID, items []PricedOrderItem, now time.Time) (*Order, error) {
	if userID == uuid.Nil {
		return nil, &ValidationError{Field: "userId", Message: "must be a valid UUID"}
	}
	if len(items) == 0 {
		return nil, &ValidationError{Field: "items", Message: "must contain at least one item"}
	}

	orderID := uuid.New()
	orderItems := make([]OrderItem, 0, len(items))
	var total Money
	seen := make(map[uuid.UUID]struct{}, len(items))
	for index, item := range items {
		field := fmt.Sprintf("items[%d]", index)
		if item.ProductID == uuid.Nil {
			return nil, &ValidationError{Field: field + ".productId", Message: "must be a valid UUID"}
		}
		if item.Quantity <= 0 {
			return nil, &ValidationError{Field: field + ".quantity", Message: "must be greater than zero"}
		}
		if !item.UnitPriceCents.IsPositive() {
			return nil, &ValidationError{Field: field + ".unitPrice", Message: "must be greater than zero"}
		}
		if _, exists := seen[item.ProductID]; exists {
			return nil, &ValidationError{Field: field + ".productId", Message: "products must not be repeated"}
		}
		seen[item.ProductID] = struct{}{}

		if item.UnitPriceCents > Money(math.MaxInt64/int64(item.Quantity)) {
			return nil, &ValidationError{Field: field + ".quantity", Message: "line total is too large"}
		}
		lineTotal := Money(item.Quantity) * item.UnitPriceCents
		if total > Money(math.MaxInt64)-lineTotal {
			return nil, &ValidationError{Field: "items", Message: "order total is too large"}
		}
		total += lineTotal

		orderItems = append(orderItems, OrderItem{
			ID:             uuid.New(),
			OrderID:        orderID,
			ProductID:      item.ProductID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
		})
	}

	now = now.UTC()
	return &Order{
		ID:         orderID,
		UserID:     userID,
		Items:      orderItems,
		TotalCents: total,
		Status:     OrderStatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func (o *Order) Cancel(now time.Time) error {
	if o.Status != OrderStatusPending {
		return ErrOrderNotPending
	}
	o.Status = OrderStatusCancelled
	o.UpdatedAt = now.UTC()
	return nil
}
