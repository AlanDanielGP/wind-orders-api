package domain

import (
	"errors"
	"testing"
)

func TestProductAndFilterValidation(t *testing.T) {
	t.Parallel()

	if err := (Product{Name: "", PriceCents: 100, Stock: 1}).Validate(); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("empty product name error = %v, want ErrInvalidInput", err)
	}
	if err := (Product{Name: "Valid", PriceCents: 100, Stock: -1}).Validate(); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("negative stock error = %v, want ErrInvalidInput", err)
	}

	minPrice := Money(500)
	maxPrice := Money(100)
	filter := ProductFilter{MinPriceCents: &minPrice, MaxPriceCents: &maxPrice}
	if err := filter.Validate(); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid range error = %v, want ErrInvalidInput", err)
	}
}

func TestNewPaginationDefaultsAndRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	pagination, err := NewPagination(0, 0)
	if err != nil {
		t.Fatalf("NewPagination(defaults) error = %v", err)
	}
	if pagination.Page != DefaultPage || pagination.PageSize != DefaultPageSize || pagination.Offset() != 0 {
		t.Fatalf("NewPagination(defaults) = %+v", pagination)
	}
	if _, err := NewPagination(1, MaxPageSize+1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("NewPagination(too large) error = %v, want ErrInvalidInput", err)
	}
}
