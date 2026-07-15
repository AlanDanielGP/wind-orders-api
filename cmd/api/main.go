package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	postgresrepo "github.com/AlanDanielGP/wind-orders-api/internal/adapters/repository/postgres"
	"github.com/AlanDanielGP/wind-orders-api/internal/adapters/security"
	"github.com/AlanDanielGP/wind-orders-api/internal/config"
	graph "github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql"
	requestloader "github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/dataloader"
	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/generated"
	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/middleware"
	"github.com/AlanDanielGP/wind-orders-api/internal/usecase"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	applicationConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	pool, err := postgresrepo.OpenPool(ctx, applicationConfig.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	userRepository := postgresrepo.NewUserRepository(pool)
	productRepository := postgresrepo.NewProductRepository(pool)
	orderRepository := postgresrepo.NewOrderRepository(pool)
	passwordHasher, err := security.NewBcryptHasher(applicationConfig.BcryptCost)
	if err != nil {
		return fmt.Errorf("configure password hasher: %w", err)
	}
	tokenService, err := security.NewJWTService(
		applicationConfig.JWTSecret,
		applicationConfig.JWTIssuer,
		applicationConfig.JWTExpiration,
		time.Now,
	)
	if err != nil {
		return fmt.Errorf("configure JWT service: %w", err)
	}

	resolver := &graph.Resolver{
		Auth:     usecase.NewAuthUseCase(userRepository, passwordHasher, tokenService, time.Now),
		Products: usecase.NewProductUseCase(productRepository),
		Orders:   usecase.NewOrderUseCase(orderRepository),
	}
	graphqlServer := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver,
	}))
	graphqlServer.SetErrorPresenter(graph.ErrorPresenter)

	mux := http.NewServeMux()
	mux.Handle("/", playground.Handler("Wind Orders GraphQL", "/query"))
	graphqlHandler := requestloader.Middleware(userRepository, productRepository)(graphqlServer)
	mux.Handle("/query", middleware.Authentication(tokenService)(graphqlHandler))
	mux.HandleFunc("/healthz", func(response http.ResponseWriter, request *http.Request) {
		healthContext, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(healthContext); err != nil {
			http.Error(response, "unhealthy", http.StatusServiceUnavailable)
			return
		}
		response.WriteHeader(http.StatusOK)
		_, _ = response.Write([]byte("ok"))
	})

	server := &http.Server{
		Addr:              ":" + applicationConfig.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownContext)
	}()

	log.Printf("GraphQL server listening on http://localhost:%s/", applicationConfig.Port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}
