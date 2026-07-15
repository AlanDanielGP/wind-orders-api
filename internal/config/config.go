package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port          string
	DatabaseURL   string
	JWTSecret     string
	JWTIssuer     string
	JWTExpiration time.Duration
	BcryptCost    int
}

func Load() (Config, error) {
	config := Config{
		Port:        envOrDefault("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTIssuer:   envOrDefault("JWT_ISSUER", "wind-orders-api"),
	}
	if config.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if config.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}

	expiration, err := time.ParseDuration(envOrDefault("JWT_EXPIRATION", "1h"))
	if err != nil || expiration <= 0 {
		return Config{}, fmt.Errorf("JWT_EXPIRATION must be a positive Go duration")
	}
	config.JWTExpiration = expiration

	cost, err := strconv.Atoi(envOrDefault("BCRYPT_COST", "12"))
	if err != nil {
		return Config{}, errors.New("BCRYPT_COST must be an integer")
	}
	config.BcryptCost = cost
	return config, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
