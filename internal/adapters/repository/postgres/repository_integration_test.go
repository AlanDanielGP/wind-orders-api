//go:build integration

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var integrationPool *pgxpool.Pool

func TestMain(m *testing.M) {
	baseURL := os.Getenv("TEST_DATABASE_URL")
	if baseURL == "" {
		fmt.Fprintln(os.Stderr, "integration tests skipped: TEST_DATABASE_URL is not set")
		os.Exit(0)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	adminConfig, err := pgxpool.ParseConfig(baseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse TEST_DATABASE_URL: %v\n", err)
		os.Exit(1)
	}
	adminConfig.ConnConfig.Database = "postgres"
	adminPool, err := pgxpool.NewWithConfig(ctx, adminConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect to PostgreSQL admin database: %v\n", err)
		os.Exit(1)
	}

	databaseName := "wind_orders_test_" + uuid.NewString()[:8]
	identifier := pgx.Identifier{databaseName}.Sanitize()
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+identifier); err != nil {
		adminPool.Close()
		fmt.Fprintf(os.Stderr, "create isolated test database: %v\n", err)
		os.Exit(1)
	}

	testConfig := adminConfig.Copy()
	testConfig.ConnConfig.Database = databaseName
	testURL := testConfig.ConnString()
	if err := applyTestMigrations(testURL); err != nil {
		_, _ = adminPool.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)")
		adminPool.Close()
		fmt.Fprintf(os.Stderr, "apply test migrations: %v\n", err)
		os.Exit(1)
	}

	integrationPool, err = OpenPool(ctx, testURL)
	if err != nil {
		_, _ = adminPool.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)")
		adminPool.Close()
		fmt.Fprintf(os.Stderr, "open isolated test database: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	integrationPool.Close()
	if _, err := adminPool.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
		fmt.Fprintf(os.Stderr, "drop isolated test database: %v\n", err)
		code = 1
	}
	adminPool.Close()
	os.Exit(code)
}

func applyTestMigrations(databaseURL string) error {
	database, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}
	defer database.Close()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return errors.New("cannot determine integration test path")
	}
	migrationsDirectory := filepath.Join(filepath.Dir(filename), "..", "..", "..", "..", "migrations")
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(database, migrationsDirectory)
}

func TestUserAndProductRepositories(t *testing.T) {
	resetIntegrationDatabase(t)
	ctx := context.Background()
	userRepository := NewUserRepository(integrationPool)
	productRepository := NewProductRepository(integrationPool)

	user := domain.User{
		ID:           uuid.New(),
		Email:        "buyer@example.com",
		PasswordHash: "$2a$12$integration-test-hash",
		CreatedAt:    time.Now().UTC(),
	}
	if err := userRepository.Create(ctx, user); err != nil {
		t.Fatalf("Create(user) error = %v", err)
	}
	duplicate := user
	duplicate.ID = uuid.New()
	if err := userRepository.Create(ctx, duplicate); !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("Create(duplicate user) error = %v, want ErrEmailAlreadyExists", err)
	}
	foundUser, err := userRepository.FindByEmail(ctx, user.Email)
	if err != nil || foundUser.ID != user.ID {
		t.Fatalf("FindByEmail() = %+v, %v", foundUser, err)
	}

	firstID := insertProduct(t, "Mechanical Keyboard", 159900, 10)
	secondID := insertProduct(t, "Budget Keyboard", 49900, 20)
	insertProduct(t, "Mouse", 79900, 30)
	minPrice := domain.Money(50000)
	result, err := productRepository.List(ctx, domain.ProductFilter{
		Name: "keyboard", MinPriceCents: &minPrice,
	}, domain.Pagination{Page: 1, PageSize: 1})
	if err != nil {
		t.Fatalf("List(products) error = %v", err)
	}
	if len(result.Items) != 1 || result.TotalCount != 1 || result.Items[0].ID != firstID {
		t.Fatalf("List(products) = %+v", result)
	}

	products, err := productRepository.FindByIDs(ctx, []uuid.UUID{secondID, firstID, uuid.New()})
	if err != nil {
		t.Fatalf("FindByIDs(products) error = %v", err)
	}
	if len(products) != 2 || products[firstID] == nil || products[secondID] == nil {
		t.Fatalf("FindByIDs(products) = %+v", products)
	}
}

func TestOrderCreateCommitsAndInsufficientStockRollsBack(t *testing.T) {
	resetIntegrationDatabase(t)
	ctx := context.Background()
	userID := insertUser(t, "orders@example.com")
	firstID := insertProduct(t, "Keyboard", 1250, 5)
	secondID := insertProduct(t, "Mouse", 499, 2)
	repository := NewOrderRepository(integrationPool)

	order, err := repository.CreateAtomic(ctx, userID, []domain.OrderRequestItem{
		{ProductID: secondID, Quantity: 1},
		{ProductID: firstID, Quantity: 2},
	})
	if err != nil {
		t.Fatalf("CreateAtomic() error = %v", err)
	}
	if order.TotalCents != 2999 || len(order.Items) != 2 {
		t.Fatalf("CreateAtomic() order = %+v", order)
	}
	assertProductStock(t, firstID, 3)
	assertProductStock(t, secondID, 1)
	assertTableCount(t, "orders", 1)

	_, err = repository.CreateAtomic(ctx, userID, []domain.OrderRequestItem{
		{ProductID: firstID, Quantity: 1},
		{ProductID: secondID, Quantity: 2},
	})
	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Fatalf("CreateAtomic(insufficient stock) error = %v, want ErrInsufficientStock", err)
	}
	assertProductStock(t, firstID, 3)
	assertProductStock(t, secondID, 1)
	assertTableCount(t, "orders", 1)
	assertTableCount(t, "order_items", 2)
}

func TestOrderCancellationRestoresStockOnceAndEnforcesOwnership(t *testing.T) {
	resetIntegrationDatabase(t)
	ctx := context.Background()
	ownerID := insertUser(t, "owner@example.com")
	otherUserID := insertUser(t, "other@example.com")
	productID := insertProduct(t, "Dock", 249900, 3)
	repository := NewOrderRepository(integrationPool)

	order, err := repository.CreateAtomic(ctx, ownerID, []domain.OrderRequestItem{{
		ProductID: productID,
		Quantity:  2,
	}})
	if err != nil {
		t.Fatalf("CreateAtomic() error = %v", err)
	}
	assertProductStock(t, productID, 1)

	if _, err := repository.CancelAtomic(ctx, otherUserID, order.ID); !errors.Is(err, domain.ErrOrderNotOwned) {
		t.Fatalf("CancelAtomic(foreign user) error = %v, want ErrOrderNotOwned", err)
	}
	assertProductStock(t, productID, 1)

	cancelled, err := repository.CancelAtomic(ctx, ownerID, order.ID)
	if err != nil {
		t.Fatalf("CancelAtomic() error = %v", err)
	}
	if cancelled.Status != domain.OrderStatusCancelled {
		t.Fatalf("CancelAtomic() status = %s", cancelled.Status)
	}
	assertProductStock(t, productID, 3)

	if _, err := repository.CancelAtomic(ctx, ownerID, order.ID); !errors.Is(err, domain.ErrOrderNotPending) {
		t.Fatalf("CancelAtomic(second attempt) error = %v, want ErrOrderNotPending", err)
	}
	assertProductStock(t, productID, 3)
}

func TestConcurrentOrdersDoNotOversellStock(t *testing.T) {
	resetIntegrationDatabase(t)
	ctx := context.Background()
	userID := insertUser(t, "concurrent@example.com")
	productID := insertProduct(t, "Last Unit", 1000, 1)
	repository := NewOrderRepository(integrationPool)

	start := make(chan struct{})
	errorsChannel := make(chan error, 2)
	var waitGroup sync.WaitGroup
	for range 2 {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			<-start
			_, err := repository.CreateAtomic(ctx, userID, []domain.OrderRequestItem{{
				ProductID: productID,
				Quantity:  1,
			}})
			errorsChannel <- err
		}()
	}
	close(start)
	waitGroup.Wait()
	close(errorsChannel)

	succeeded := 0
	insufficient := 0
	for err := range errorsChannel {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, domain.ErrInsufficientStock):
			insufficient++
		default:
			t.Fatalf("CreateAtomic(concurrent) unexpected error = %v", err)
		}
	}
	if succeeded != 1 || insufficient != 1 {
		t.Fatalf("concurrent results: succeeded=%d insufficient=%d", succeeded, insufficient)
	}
	assertProductStock(t, productID, 0)
	assertTableCount(t, "orders", 1)
}

func resetIntegrationDatabase(t *testing.T) {
	t.Helper()
	_, err := integrationPool.Exec(context.Background(), `
		TRUNCATE TABLE order_items, orders, products, users CASCADE
	`)
	if err != nil {
		t.Fatalf("reset integration database: %v", err)
	}
}

func insertUser(t *testing.T, email string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := integrationPool.Exec(context.Background(), `
		INSERT INTO users (id, email, password_hash) VALUES ($1, $2, $3)
	`, id, email, "$2a$12$integration-test-hash")
	if err != nil {
		t.Fatalf("insert test user: %v", err)
	}
	return id
}

func insertProduct(t *testing.T, name string, priceCents domain.Money, stock int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := integrationPool.Exec(context.Background(), `
		INSERT INTO products (id, name, price_cents, stock) VALUES ($1, $2, $3, $4)
	`, id, name, priceCents, stock)
	if err != nil {
		t.Fatalf("insert test product: %v", err)
	}
	return id
}

func assertProductStock(t *testing.T, productID uuid.UUID, want int) {
	t.Helper()
	var got int
	if err := integrationPool.QueryRow(context.Background(), `
		SELECT stock FROM products WHERE id = $1
	`, productID).Scan(&got); err != nil {
		t.Fatalf("read product stock: %v", err)
	}
	if got != want {
		t.Fatalf("product %s stock = %d, want %d", productID, got, want)
	}
}

func assertTableCount(t *testing.T, table string, want int) {
	t.Helper()
	allowed := map[string]bool{"orders": true, "order_items": true}
	if !allowed[table] {
		t.Fatalf("unsupported test table %q", table)
	}
	var got int
	if err := integrationPool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&got); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if got != want {
		t.Fatalf("%s count = %d, want %d", table, got, want)
	}
}
