package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *OrderRepository) CreateAtomic(
	ctx context.Context,
	userID uuid.UUID,
	items []domain.OrderRequestItem,
) (*domain.Order, error) {
	if err := domain.ValidateOrderRequest(items); err != nil {
		return nil, err
	}

	requests := append([]domain.OrderRequestItem(nil), items...)
	sort.Slice(requests, func(i, j int) bool {
		return requests[i].ProductID.String() < requests[j].ProductID.String()
	})

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return nil, fmt.Errorf("begin create order transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	products, err := lockProducts(ctx, tx, productIDs(requests))
	if err != nil {
		return nil, err
	}

	pricedItems := make([]domain.PricedOrderItem, 0, len(requests))
	for _, request := range requests {
		product, exists := products[request.ProductID]
		if !exists {
			return nil, domain.ErrProductNotFound
		}
		if product.Stock < request.Quantity {
			return nil, &domain.StockError{
				ProductID: product.ID.String(),
				Available: product.Stock,
				Requested: request.Quantity,
			}
		}
		pricedItems = append(pricedItems, domain.PricedOrderItem{
			ProductID:      product.ID,
			Quantity:       request.Quantity,
			UnitPriceCents: product.PriceCents,
		})
	}

	order, err := domain.NewOrder(userID, pricedItems, time.Now())
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO orders (id, user_id, total_cents, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, order.ID, order.UserID, order.TotalCents, order.Status, order.CreatedAt, order.UpdatedAt); err != nil {
		return nil, fmt.Errorf("insert order: %w", err)
	}

	for _, item := range order.Items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_items (id, order_id, product_id, quantity, unit_price_cents)
			VALUES ($1, $2, $3, $4, $5)
		`, item.ID, item.OrderID, item.ProductID, item.Quantity, item.UnitPriceCents); err != nil {
			return nil, fmt.Errorf("insert order item: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE products
			SET stock = stock - $2, updated_at = $3
			WHERE id = $1
		`, item.ProductID, item.Quantity, order.CreatedAt); err != nil {
			return nil, fmt.Errorf("decrement product stock: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create order transaction: %w", err)
	}
	return order, nil
}

func (r *OrderRepository) CancelAtomic(
	ctx context.Context,
	userID, orderID uuid.UUID,
) (*domain.Order, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return nil, fmt.Errorf("begin cancel order transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	order := &domain.Order{}
	var status string
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, total_cents, status::text, created_at, updated_at
		FROM orders
		WHERE id = $1
		FOR UPDATE
	`, orderID).Scan(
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
		return nil, fmt.Errorf("lock order for cancellation: %w", err)
	}
	order.Status = domain.OrderStatus(status)
	if order.UserID != userID {
		return nil, domain.ErrOrderNotOwned
	}
	if order.Status != domain.OrderStatusPending {
		return nil, domain.ErrOrderNotPending
	}

	itemsByOrder, err := r.loadItems(ctx, tx, []uuid.UUID{orderID})
	if err != nil {
		return nil, err
	}
	order.Items = itemsByOrder[orderID]
	if len(order.Items) == 0 {
		return nil, errors.New("cannot cancel order without items")
	}

	sort.Slice(order.Items, func(i, j int) bool {
		return order.Items[i].ProductID.String() < order.Items[j].ProductID.String()
	})
	ids := make([]uuid.UUID, len(order.Items))
	for index, item := range order.Items {
		ids[index] = item.ProductID
	}
	if err := lockProductIDs(ctx, tx, ids); err != nil {
		return nil, err
	}

	updatedAt := time.Now().UTC()
	commandTag, err := tx.Exec(ctx, `
		UPDATE orders
		SET status = 'CANCELLED', updated_at = $2
		WHERE id = $1 AND status = 'PENDING'
	`, order.ID, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("mark order cancelled: %w", err)
	}
	if commandTag.RowsAffected() != 1 {
		return nil, domain.ErrOrderNotPending
	}

	for _, item := range order.Items {
		if _, err := tx.Exec(ctx, `
			UPDATE products
			SET stock = stock + $2, updated_at = $3
			WHERE id = $1
		`, item.ProductID, item.Quantity, updatedAt); err != nil {
			return nil, fmt.Errorf("restore product stock: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cancel order transaction: %w", err)
	}
	order.Status = domain.OrderStatusCancelled
	order.UpdatedAt = updatedAt
	return order, nil
}

func productIDs(items []domain.OrderRequestItem) []uuid.UUID {
	ids := make([]uuid.UUID, len(items))
	for index, item := range items {
		ids[index] = item.ProductID
	}
	return ids
}

func lockProducts(
	ctx context.Context,
	tx pgx.Tx,
	ids []uuid.UUID,
) (map[uuid.UUID]domain.Product, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, name, price_cents, stock, created_at, updated_at
		FROM products
		WHERE id = ANY($1)
		ORDER BY id
		FOR UPDATE
	`, ids)
	if err != nil {
		return nil, fmt.Errorf("lock products: %w", err)
	}
	defer rows.Close()

	products := make(map[uuid.UUID]domain.Product, len(ids))
	for rows.Next() {
		var product domain.Product
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.PriceCents,
			&product.Stock,
			&product.CreatedAt,
			&product.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan locked product: %w", err)
		}
		products[product.ID] = product
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locked products: %w", err)
	}
	return products, nil
}

func lockProductIDs(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) error {
	rows, err := tx.Query(ctx, `
		SELECT id
		FROM products
		WHERE id = ANY($1)
		ORDER BY id
		FOR UPDATE
	`, ids)
	if err != nil {
		return fmt.Errorf("lock products for cancellation: %w", err)
	}
	defer rows.Close()

	locked := 0
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan product lock: %w", err)
		}
		locked++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate product locks: %w", err)
	}
	if locked != len(ids) {
		return domain.ErrProductNotFound
	}
	return nil
}

var _ domain.OrderRepository = (*OrderRepository)(nil)
