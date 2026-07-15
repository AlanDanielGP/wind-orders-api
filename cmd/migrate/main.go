package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/AlanDanielGP/wind-orders-api/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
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
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	database, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() {
		if closeErr := database.Close(); closeErr != nil {
			log.Printf("close migration database connection: %v", closeErr)
		}
	}()
	if err := database.Ping(); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	goose.SetBaseFS(migrations.Files)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set migration dialect: %w", err)
	}
	switch command {
	case "up":
		err = goose.Up(database, ".")
	case "down":
		err = goose.Down(database, ".")
	case "status":
		err = goose.Status(database, ".")
	default:
		return fmt.Errorf("unsupported migration command %q (use up, down, or status)", command)
	}
	if err != nil {
		return fmt.Errorf("migration %s: %w", command, err)
	}
	return nil
}
