package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	"sort"
)

//go:generate minimock -i route256/cart/internal/domain/cart/service.Repository -o ./minimock/repository_mock.go -n RepositoryMock -p service_test
type Repository interface {
	AddItem(ctx context.Context, item model.Item) error
	GetItemsByUserID(ctx context.Context, userID uint64) ([]model.Item, error)
	DeleteItem(ctx context.Context, userID uint64, skuID uint64) error
	DeleteItemsByUserID(ctx context.Context, userID uint64) error
}

//go:generate minimock -i route256/cart/internal/domain/cart/service.ProductService -o ./minimock/product_service_mock.go -n ProductServiceMock -p service_test
type ProductService interface {
	GetOneProductBySku(ctx context.Context, sku uint64) (*model.Product, error)
	GetProducts(ctx context.Context, count int, startAfterSku uint64) ([]model.Product, error)
}

type CartService struct {
	repository     Repository
	productService ProductService
}

func New(repository Repository, productService ProductService) *CartService {
	return &CartService{repository: repository, productService: productService}
}

func (cs *CartService) AddItemToCart(ctx context.Context, item model.Item) error {
	_, err := cs.productService.GetOneProductBySku(ctx, item.SkuID)
	if err != nil {
		return err
	}

	if err := cs.repository.AddItem(ctx, item); err != nil {
		return err
	}
	return nil
}

func (cs *CartService) GetCart(ctx context.Context, userID uint64) (*dto.CartResponse, error) {
	items, err := cs.repository.GetItemsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, model.ErrCartNotFound
	}

	resp := dto.CartResponse{
		Items: make([]dto.CartItems, 0, len(items)),
	}
	var total uint64
	for _, item := range items {
		p, err := cs.productService.GetOneProductBySku(ctx, item.SkuID)
		if err != nil {
			return nil, err
		}

		if item.Count > math.MaxUint32 {
			slog.Error("count overflow", "count", item.Count)
			return nil, fmt.Errorf("count overflow: %d", item.Count)
		}
		count := uint32(item.Count) // #nosec G115 — проверку на переполнение сделали выше

		if p.Sku > math.MaxInt64 {
			slog.Error("sku overflow", "sku", p.Sku)
			return nil, fmt.Errorf("sku overflow: %d", p.Sku)
		}
		s := int64(p.Sku) // #nosec G115 — проверку на переполнение сделали выше
		resp.Items = append(resp.Items, dto.CartItems{
			Sku:   s,
			Name:  p.Name,
			Count: count,
			Price: p.Price,
		})

		total += uint64(p.Price) * uint64(count)
	}

	sort.Slice(resp.Items, func(i, j int) bool { return resp.Items[i].Sku < resp.Items[j].Sku })
	resp.TotalPrice = total
	return &resp, nil
}

func (cs *CartService) ClearCartByUserID(ctx context.Context, userID uint64) error {
	return cs.repository.DeleteItemsByUserID(ctx, userID)
}

func (cs *CartService) DeleteItemFromCart(ctx context.Context, userID uint64, skuID uint64) error {
	return cs.repository.DeleteItem(ctx, userID, skuID)
}
