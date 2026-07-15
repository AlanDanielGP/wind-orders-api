package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Money is represented in the smallest currency unit to avoid binary floating
// point errors in the domain and persistence layers.
type Money int64

func (m Money) IsPositive() bool { return m > 0 }

type Product struct {
	ID         uuid.UUID
	Name       string
	PriceCents Money
	Stock      int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (p Product) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return &ValidationError{Field: "name", Message: "must not be empty"}
	}
	if !p.PriceCents.IsPositive() {
		return &ValidationError{Field: "price", Message: "must be greater than zero"}
	}
	if p.Stock < 0 {
		return &ValidationError{Field: "stock", Message: "must not be negative"}
	}
	return nil
}

type ProductFilter struct {
	Name          string
	MinPriceCents *Money
	MaxPriceCents *Money
}

func (f ProductFilter) Validate() error {
	if f.MinPriceCents != nil && *f.MinPriceCents < 0 {
		return &ValidationError{Field: "minPrice", Message: "must not be negative"}
	}
	if f.MaxPriceCents != nil && *f.MaxPriceCents < 0 {
		return &ValidationError{Field: "maxPrice", Message: "must not be negative"}
	}
	if f.MinPriceCents != nil && f.MaxPriceCents != nil && *f.MinPriceCents > *f.MaxPriceCents {
		return &ValidationError{Field: "priceRange", Message: "minimum price must not exceed maximum price"}
	}
	return nil
}
