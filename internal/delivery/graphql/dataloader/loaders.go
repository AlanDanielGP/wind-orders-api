package dataloader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
	graphdataloader "github.com/graph-gophers/dataloader/v7"
)

var ErrLoadersMissing = errors.New("request data loaders are missing")

type Loaders struct {
	Users    *graphdataloader.Loader[uuid.UUID, *domain.User]
	Products *graphdataloader.Loader[uuid.UUID, *domain.Product]
}

func New(users domain.UserRepository, products domain.ProductRepository) *Loaders {
	return &Loaders{
		Users: graphdataloader.NewBatchedLoader(
			userBatch(users),
			graphdataloader.WithWait[uuid.UUID, *domain.User](time.Millisecond),
			graphdataloader.WithBatchCapacity[uuid.UUID, *domain.User](100),
		),
		Products: graphdataloader.NewBatchedLoader(
			productBatch(products),
			graphdataloader.WithWait[uuid.UUID, *domain.Product](time.Millisecond),
			graphdataloader.WithBatchCapacity[uuid.UUID, *domain.Product](100),
		),
	}
}

func userBatch(
	repository domain.UserRepository,
) graphdataloader.BatchFunc[uuid.UUID, *domain.User] {
	return func(ctx context.Context, keys []uuid.UUID) []*graphdataloader.Result[*domain.User] {
		users, err := repository.FindByIDs(ctx, keys)
		results := make([]*graphdataloader.Result[*domain.User], len(keys))
		if err != nil {
			for index := range results {
				results[index] = &graphdataloader.Result[*domain.User]{Error: fmt.Errorf("batch users: %w", err)}
			}
			return results
		}
		for index, key := range keys {
			user := users[key]
			if user == nil {
				results[index] = &graphdataloader.Result[*domain.User]{Error: domain.ErrUserNotFound}
				continue
			}
			results[index] = &graphdataloader.Result[*domain.User]{Data: user}
		}
		return results
	}
}

func productBatch(
	repository domain.ProductRepository,
) graphdataloader.BatchFunc[uuid.UUID, *domain.Product] {
	return func(ctx context.Context, keys []uuid.UUID) []*graphdataloader.Result[*domain.Product] {
		products, err := repository.FindByIDs(ctx, keys)
		results := make([]*graphdataloader.Result[*domain.Product], len(keys))
		if err != nil {
			for index := range results {
				results[index] = &graphdataloader.Result[*domain.Product]{Error: fmt.Errorf("batch products: %w", err)}
			}
			return results
		}
		for index, key := range keys {
			product := products[key]
			if product == nil {
				results[index] = &graphdataloader.Result[*domain.Product]{Error: domain.ErrProductNotFound}
				continue
			}
			results[index] = &graphdataloader.Result[*domain.Product]{Data: product}
		}
		return results
	}
}

type contextKey struct{}

func Middleware(
	users domain.UserRepository,
	products domain.ProductRepository,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			loaders := New(users, products)
			ctx := context.WithValue(request.Context(), contextKey{}, loaders)
			next.ServeHTTP(response, request.WithContext(ctx))
		})
	}
}

func FromContext(ctx context.Context) (*Loaders, error) {
	loaders, ok := ctx.Value(contextKey{}).(*Loaders)
	if !ok || loaders == nil {
		return nil, ErrLoadersMissing
	}
	return loaders, nil
}
