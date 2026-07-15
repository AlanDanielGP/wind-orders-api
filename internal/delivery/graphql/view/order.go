package view

import (
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "PENDING"
	OrderStatusConfirmed OrderStatus = "CONFIRMED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)

func (status OrderStatus) IsValid() bool {
	switch status {
	case OrderStatusPending, OrderStatusConfirmed, OrderStatusCancelled:
		return true
	default:
		return false
	}
}

func (status OrderStatus) String() string { return string(status) }

func (status OrderStatus) MarshalGQL(writer io.Writer) {
	_, _ = fmt.Fprintf(writer, "%q", status.String())
}

func (status *OrderStatus) UnmarshalGQL(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("OrderStatus must be a string")
	}
	parsed := OrderStatus(raw)
	if !parsed.IsValid() {
		return fmt.Errorf("invalid OrderStatus %q", raw)
	}
	*status = parsed
	return nil
}

type Order struct {
	ID        string
	UserID    uuid.UUID
	Items     []*OrderItem
	Total     float64
	Status    OrderStatus
	CreatedAt time.Time
}

type OrderItem struct {
	ProductID uuid.UUID
	Quantity  int
	UnitPrice float64
}
