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

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

func (r *OrderRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	order := &domain.Order{}
	var status string
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, total_cents, status::text, created_at, updated_at
		FROM orders
		WHERE id = $1
	`, id).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalCents,
		&status,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOrderNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select order by id: %w", err)
	}
	order.Status = domain.OrderStatus(status)

	items, err := r.loadItems(ctx, r.pool, []uuid.UUID{id})
	if err != nil {
		return nil, err
	}
	order.Items = items[id]
	return order, nil
}

func (r *OrderRepository) ListByUser(
	ctx context.Context,
	userID uuid.UUID,
	pagination domain.Pagination,
) (domain.OrderPage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, total_cents, status::text, created_at, updated_at, count(*) OVER()
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`, userID, pagination.PageSize, pagination.Offset())
	if err != nil {
		return domain.OrderPage{}, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	result := domain.OrderPage{
		Items:    make([]domain.Order, 0, pagination.PageSize),
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	}
	orderIDs := make([]uuid.UUID, 0, pagination.PageSize)
	for rows.Next() {
		var order domain.Order
		var status string
		if err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalCents,
			&status,
			&order.CreatedAt,
			&order.UpdatedAt,
			&result.TotalCount,
		); err != nil {
			return domain.OrderPage{}, fmt.Errorf("scan order list: %w", err)
		}
		order.Status = domain.OrderStatus(status)
		result.Items = append(result.Items, order)
		orderIDs = append(orderIDs, order.ID)
	}
	if err := rows.Err(); err != nil {
		return domain.OrderPage{}, fmt.Errorf("iterate order list: %w", err)
	}

	items, err := r.loadItems(ctx, r.pool, orderIDs)
	if err != nil {
		return domain.OrderPage{}, err
	}
	for index := range result.Items {
		result.Items[index].Items = items[result.Items[index].ID]
	}
	return result, nil
}

type queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (r *OrderRepository) loadItems(
	ctx context.Context,
	db queryer,
	orderIDs []uuid.UUID,
) (map[uuid.UUID][]domain.OrderItem, error) {
	result := make(map[uuid.UUID][]domain.OrderItem, len(orderIDs))
	if len(orderIDs) == 0 {
		return result, nil
	}

	rows, err := db.Query(ctx, `
		SELECT id, order_id, product_id, quantity, unit_price_cents
		FROM order_items
		WHERE order_id = ANY($1)
		ORDER BY order_id, id
	`, orderIDs)
	if err != nil {
		return nil, fmt.Errorf("select order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item domain.OrderItem
		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.ProductID,
			&item.Quantity,
			&item.UnitPriceCents,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		result[item.OrderID] = append(result[item.OrderID], item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}
	return result, nil
}
