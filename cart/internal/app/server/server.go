package server

import (
	"context"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
)

const (
	UserID = "user_id"
	SkuID  = "sku_id"
)

//go:generate minimock -i CartService -o ./minimock/cart_service_mock.go -n CartServiceMock -p server_test
type CartService interface {
	AddItemToCart(ctx context.Context, item model.Item) error
	ClearCartByUserID(ctx context.Context, userID uint64) error
	DeleteItemFromCart(ctx context.Context, userID uint64, skuID uint64) error
	GetCart(ctx context.Context, userID uint64) (*dto.CartResponse, error)
	Checkout(ctx context.Context, userID int64) (int64, error)
}

type Server struct {
	cartService CartService
}

func New(cartService CartService) *Server {
	return &Server{
		cartService: cartService,
	}
}
