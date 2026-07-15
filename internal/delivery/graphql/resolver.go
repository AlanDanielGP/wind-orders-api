package graphql

import "github.com/AlanDanielGP/wind-orders-api/internal/usecase"

type Resolver struct {
	Auth     *usecase.AuthUseCase
	Products *usecase.ProductUseCase
	Orders   *usecase.OrderUseCase
}
