package graphql

import (
	"math"

	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/model"
	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/view"
	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/AlanDanielGP/wind-orders-api/internal/usecase"
	"github.com/google/uuid"
)

func authPayload(result *usecase.AuthResult) *model.AuthPayload {
	return &model.AuthPayload{
		Token:     result.Token,
		ExpiresAt: result.ExpiresAt,
		User:      userModel(&result.User),
	}
}

func userModel(user *domain.User) *model.User {
	return &model.User{
		ID:        user.ID.String(),
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}
}

func productModel(product *domain.Product) *model.Product {
	return &model.Product{
		ID:    product.ID.String(),
		Name:  product.Name,
		Price: moneyToFloat(product.PriceCents),
		Stock: product.Stock,
	}
}

func orderView(order *domain.Order) *view.Order {
	items := make([]*view.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, &view.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: moneyToFloat(item.UnitPriceCents),
		})
	}
	return &view.Order{
		ID:        order.ID.String(),
		UserID:    order.UserID,
		Items:     items,
		Total:     moneyToFloat(order.TotalCents),
		Status:    view.OrderStatus(order.Status),
		CreatedAt: order.CreatedAt,
	}
}

func pageInfo(page, pageSize, totalCount int) *model.PageInfo {
	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + pageSize - 1) / pageSize
	}
	return &model.PageInfo{
		Page:       page,
		PageSize:   pageSize,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}
}

func productFilter(input *model.ProductFilter) (domain.ProductFilter, error) {
	if input == nil {
		return domain.ProductFilter{}, nil
	}
	filter := domain.ProductFilter{}
	if input.Name != nil {
		filter.Name = *input.Name
	}
	var err error
	filter.MinPriceCents, err = optionalMoney("minPrice", input.MinPrice)
	if err != nil {
		return domain.ProductFilter{}, err
	}
	filter.MaxPriceCents, err = optionalMoney("maxPrice", input.MaxPrice)
	if err != nil {
		return domain.ProductFilter{}, err
	}
	return filter, nil
}

func optionalMoney(field string, value *float64) (*domain.Money, error) {
	if value == nil {
		return nil, nil
	}
	if math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 {
		return nil, &domain.ValidationError{Field: field, Message: "must be a non-negative monetary amount"}
	}
	scaled := *value * 100
	rounded := math.Round(scaled)
	if math.Abs(scaled-rounded) > 1e-7 || rounded > math.MaxInt64 {
		return nil, &domain.ValidationError{Field: field, Message: "must contain at most two decimal places"}
	}
	money := domain.Money(int64(rounded))
	return &money, nil
}

func moneyToFloat(value domain.Money) float64 { return float64(value) / 100 }

func parseUUID(field, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, &domain.ValidationError{Field: field, Message: "must be a valid UUID"}
	}
	return id, nil
}
