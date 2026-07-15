package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	postgresrepo "github.com/AlanDanielGP/wind-orders-api/internal/adapters/repository/postgres"
	"github.com/AlanDanielGP/wind-orders-api/seed"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := postgresrepo.OpenPool(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, seed.ProductsSQL); err != nil {
		return fmt.Errorf("seed products: %w", err)
	}
	log.Println("product seed applied")
	return nil
}
