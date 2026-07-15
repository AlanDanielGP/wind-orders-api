package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	graph "github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql"
	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/generated"
)

func main() {
	port := envOrDefault("PORT", "8080")

	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{
		Resolvers: &graph.Resolver{},
	}))

	http.Handle("/", playground.Handler("Wind Orders GraphQL", "/query"))
	http.Handle("/query", srv)

	log.Printf("GraphQL server listening on http://localhost:%s/", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
