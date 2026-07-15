package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	product := &domain.Product{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, price_cents, stock, created_at, updated_at
		FROM products
		WHERE id = $1
	`, id).Scan(
		&product.ID,
		&product.Name,
		&product.PriceCents,
		&product.Stock,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select product by id: %w", err)
	}
	return product, nil
}

func (r *ProductRepository) FindByIDs(
	ctx context.Context,
	ids []uuid.UUID,
) (map[uuid.UUID]*domain.Product, error) {
	result := make(map[uuid.UUID]*domain.Product, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, name, price_cents, stock, created_at, updated_at
		FROM products
		WHERE id = ANY($1)
	`, ids)
	if err != nil {
		return nil, fmt.Errorf("select products by ids: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		product := &domain.Product{}
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.PriceCents,
			&product.Stock,
			&product.CreatedAt,
			&product.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		result[product.ID] = product
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return result, nil
}

func (r *ProductRepository) List(
	ctx context.Context,
	filter domain.ProductFilter,
	pagination domain.Pagination,
) (domain.ProductPage, error) {
	var minPrice any
	if filter.MinPriceCents != nil {
		minPrice = int64(*filter.MinPriceCents)
	}
	var maxPrice any
	if filter.MaxPriceCents != nil {
		maxPrice = int64(*filter.MaxPriceCents)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, name, price_cents, stock, created_at, updated_at, count(*) OVER()
		FROM products
		WHERE ($1 = '' OR name ILIKE '%' || $1 || '%')
		  AND ($2::bigint IS NULL OR price_cents >= $2)
		  AND ($3::bigint IS NULL OR price_cents <= $3)
		ORDER BY name ASC, id ASC
		LIMIT $4 OFFSET $5
	`, filter.Name, minPrice, maxPrice, pagination.PageSize, pagination.Offset())
	if err != nil {
		return domain.ProductPage{}, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	result := domain.ProductPage{
		Items:    make([]domain.Product, 0, pagination.PageSize),
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	}
	for rows.Next() {
		var product domain.Product
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.PriceCents,
			&product.Stock,
			&product.CreatedAt,
			&product.UpdatedAt,
			&result.TotalCount,
		); err != nil {
			return domain.ProductPage{}, fmt.Errorf("scan product list: %w", err)
		}
		result.Items = append(result.Items, product)
	}
	if err := rows.Err(); err != nil {
		return domain.ProductPage{}, fmt.Errorf("iterate product list: %w", err)
	}
	return result, nil
}

var _ domain.ProductRepository = (*ProductRepository)(nil)
