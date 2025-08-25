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

type CartService interface {
	AddItemToCart(ctx context.Context, item *model.Item) error
	ClearCartByUserID(ctx context.Context, userID uint64) error
	DeleteItemFromCart(ctx context.Context, userID uint64, skuID uint64) error
	GetCart(ctx context.Context, userID uint64) (*dto.CartResponse, error)
}

type Server struct {
	cartService CartService
}

func New(cartService CartService) *Server {
	return &Server{
		cartService: cartService,
	}
}
