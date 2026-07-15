package graphql

// This file will be automatically regenerated based on the schema, any resolver
// implementations will be copied through when generating.

import (
	"context"
	"fmt"

	requestloader "github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/dataloader"
	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/generated"
	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/middleware"
	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/model"
	"github.com/AlanDanielGP/wind-orders-api/internal/delivery/graphql/view"
	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
)

func (r *mutationResolver) Register(ctx context.Context, input model.RegisterInput) (*model.AuthPayload, error) {
	result, err := r.Auth.Register(ctx, input.Email, input.Password)
	if err != nil {
		return nil, err
	}
	return authPayload(result), nil
}

func (r *mutationResolver) Login(ctx context.Context, input model.LoginInput) (*model.AuthPayload, error) {
	result, err := r.Auth.Login(ctx, input.Email, input.Password)
	if err != nil {
		return nil, err
	}
	return authPayload(result), nil
}

func (r *mutationResolver) CreateOrder(ctx context.Context, input model.CreateOrderInput) (*view.Order, error) {
	identity, err := middleware.IdentityFromContext(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]domain.OrderRequestItem, 0, len(input.Items))
	for index, inputItem := range input.Items {
		if inputItem == nil {
			return nil, &domain.ValidationError{
				Field:   fmt.Sprintf("items[%d]", index),
				Message: "must not be null",
			}
		}
		productID, err := parseUUID(fmt.Sprintf("items[%d].productId", index), inputItem.ProductID)
		if err != nil {
			return nil, err
		}
		items = append(items, domain.OrderRequestItem{ProductID: productID, Quantity: inputItem.Quantity})
	}

	order, err := r.Orders.Create(ctx, identity, items)
	if err != nil {
		return nil, err
	}
	return orderView(order), nil
}

func (r *mutationResolver) CancelOrder(ctx context.Context, id string) (*view.Order, error) {
	identity, err := middleware.IdentityFromContext(ctx)
	if err != nil {
		return nil, err
	}
	orderID, err := parseUUID("id", id)
	if err != nil {
		return nil, err
	}
	order, err := r.Orders.Cancel(ctx, identity, orderID)
	if err != nil {
		return nil, err
	}
	return orderView(order), nil
}

func (r *orderResolver) User(ctx context.Context, obj *view.Order) (*model.User, error) {
	loaders, err := requestloader.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	user, err := loaders.Users.Load(ctx, obj.UserID)()
	if err != nil {
		return nil, err
	}
	return userModel(user), nil
}

func (r *orderItemResolver) Product(ctx context.Context, obj *view.OrderItem) (*model.Product, error) {
	loaders, err := requestloader.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	product, err := loaders.Products.Load(ctx, obj.ProductID)()
	if err != nil {
		return nil, err
	}
	return productModel(product), nil
}

func (r *queryResolver) Products(
	ctx context.Context,
	filter *model.ProductFilter,
	page int,
	pageSize int,
) (*model.ProductPage, error) {
	identity, err := middleware.IdentityFromContext(ctx)
	if err != nil {
		return nil, err
	}
	domainFilter, err := productFilter(filter)
	if err != nil {
		return nil, err
	}
	result, err := r.Resolver.Products.List(ctx, identity, domainFilter, page, pageSize)
	if err != nil {
		return nil, err
	}

	nodes := make([]*model.Product, 0, len(result.Items))
	for index := range result.Items {
		nodes = append(nodes, productModel(&result.Items[index]))
	}
	return &model.ProductPage{
		Nodes:    nodes,
		PageInfo: pageInfo(result.Page, result.PageSize, result.TotalCount),
	}, nil
}

func (r *queryResolver) Product(ctx context.Context, id string) (*model.Product, error) {
	identity, err := middleware.IdentityFromContext(ctx)
	if err != nil {
		return nil, err
	}
	productID, err := parseUUID("id", id)
	if err != nil {
		return nil, err
	}
	product, err := r.Resolver.Products.Get(ctx, identity, productID)
	if err != nil {
		return nil, err
	}
	return productModel(product), nil
}

func (r *queryResolver) MyOrders(ctx context.Context, page int, pageSize int) (*model.OrderPage, error) {
	identity, err := middleware.IdentityFromContext(ctx)
	if err != nil {
		return nil, err
	}
	result, err := r.Orders.ListMine(ctx, identity, page, pageSize)
	if err != nil {
		return nil, err
	}

	nodes := make([]*view.Order, 0, len(result.Items))
	for index := range result.Items {
		nodes = append(nodes, orderView(&result.Items[index]))
	}
	return &model.OrderPage{
		Nodes:    nodes,
		PageInfo: pageInfo(result.Page, result.PageSize, result.TotalCount),
	}, nil
}

func (r *queryResolver) Order(ctx context.Context, id string) (*view.Order, error) {
	identity, err := middleware.IdentityFromContext(ctx)
	if err != nil {
		return nil, err
	}
	orderID, err := parseUUID("id", id)
	if err != nil {
		return nil, err
	}
	order, err := r.Orders.Get(ctx, identity, orderID)
	if err != nil {
		return nil, err
	}
	return orderView(order), nil
}

func (r *Resolver) Mutation() generated.MutationResolver { return &mutationResolver{r} }
func (r *Resolver) Order() generated.OrderResolver       { return &orderResolver{r} }
func (r *Resolver) OrderItem() generated.OrderItemResolver {
	return &orderItemResolver{r}
}
func (r *Resolver) Query() generated.QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type orderResolver struct{ *Resolver }
type orderItemResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
