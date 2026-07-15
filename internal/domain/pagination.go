package domain

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type Pagination struct {
	Page     int
	PageSize int
}

func NewPagination(page, pageSize int) (Pagination, error) {
	if page == 0 {
		page = DefaultPage
	}
	if pageSize == 0 {
		pageSize = DefaultPageSize
	}
	if page < 1 {
		return Pagination{}, &ValidationError{Field: "page", Message: "must be at least 1"}
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		return Pagination{}, &ValidationError{Field: "pageSize", Message: "must be between 1 and 100"}
	}
	return Pagination{Page: page, PageSize: pageSize}, nil
}

func (p Pagination) Offset() int { return (p.Page - 1) * p.PageSize }

type ProductPage struct {
	Items      []Product
	TotalCount int
	Page       int
	PageSize   int
}

type OrderPage struct {
	Items      []Order
	TotalCount int
	Page       int
	PageSize   int
}
