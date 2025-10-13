package service

import (
	"context"
	"fmt"
	"math"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	"route256/cart/internal/infra/logger"
	"route256/cart/internal/infra/tracing"
	"route256/cart/pkg/loms/v1"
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
	GetManyProductsBySkus(ctx context.Context, skus []uint64) ([]model.Product, error)
}

//go:generate minimock -i route256/cart/internal/domain/cart/service.LomsClientInterface -o ./minimock/loms_client_mock.go -n LomsClientInterfaceMock -p service_test
type LomsClientInterface interface {
	OrderCreate(ctx context.Context, userID int64, items []loms.Item) (int64, error)
	StocksInfo(ctx context.Context, sku int64) (uint32, error)
}

type CartService struct {
	repository     Repository
	productService ProductService
	lomsClient     LomsClientInterface
	tracer         tracing.Tracer
}

func New(repository Repository, productService ProductService, lomsClient LomsClientInterface, tracer tracing.Tracer) *CartService {
	return &CartService{repository: repository, productService: productService, lomsClient: lomsClient, tracer: tracer}
}

func (cs *CartService) AddItemToCart(ctx context.Context, item model.Item) error {
	ctx, span := cs.tracer.Start(ctx, "AddItemToCart")
	defer span.End()

	_, err := cs.productService.GetOneProductBySku(ctx, item.SkuID)
	if err != nil {
		return err
	}

	availableItemCount, err := cs.lomsClient.StocksInfo(ctx, int64(item.SkuID)) // #nosec G115
	if err != nil {
		return err
	}

	items, err := cs.repository.GetItemsByUserID(ctx, item.UserID)
	if err != nil {
		return err
	}
	currentCount := uint64(0)
	for _, it := range items {
		if it.SkuID == item.SkuID {
			currentCount += it.Count
			break
		}
	}
	if currentCount+item.Count > uint64(availableItemCount) {
		return model.ErrStockOverflow
	}

	return cs.repository.AddItem(ctx, item)
}

func (cs *CartService) GetCart(ctx context.Context, userID uint64) (*dto.CartResponse, error) {
	ctx, span := cs.tracer.Start(ctx, "GetCart")
	defer span.End()

	items, err := cs.repository.GetItemsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, model.ErrCartNotFound
	}

	skus := make([]uint64, 0, len(items))
	for _, it := range items {
		skus = append(skus, it.SkuID)
	}

	products, err := cs.productService.GetManyProductsBySkus(ctx, skus)
	if err != nil {
		return nil, err
	}
	prodMap := make(map[uint64]model.Product, len(products))
	for _, p := range products {
		prodMap[p.Sku] = p
	}

	resp := dto.CartResponse{
		Items: make([]dto.CartItem, 0, len(items)),
	}
	var total uint64
	for _, item := range items {
		p, ok := prodMap[item.SkuID]
		if !ok {
			return nil, fmt.Errorf("IllegalStateException sku with id: %d, not found", item.SkuID)
		}

		if item.Count > math.MaxUint32 {
			logger.ErrorwCtx(ctx, "count overflow", "count", item.Count)
			return nil, fmt.Errorf("count overflow: %d", item.Count)
		}
		count := uint32(item.Count) // #nosec G115 — проверку на переполнение сделали выше

		if p.Sku > math.MaxInt64 {
			logger.ErrorwCtx(ctx, "sku overflow", "sku", p.Sku)
			return nil, fmt.Errorf("sku overflow: %d", p.Sku)
		}
		s := int64(p.Sku) // #nosec G115 — проверку на переполнение сделали выше
		resp.Items = append(resp.Items, dto.CartItem{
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
	ctx, span := cs.tracer.Start(ctx, "ClearCartByUserID")
	defer span.End()

	return cs.repository.DeleteItemsByUserID(ctx, userID)
}

func (cs *CartService) DeleteItemFromCart(ctx context.Context, userID uint64, skuID uint64) error {
	ctx, span := cs.tracer.Start(ctx, "DeleteItemFromCart")
	defer span.End()

	return cs.repository.DeleteItem(ctx, userID, skuID)
}

func (cs *CartService) Checkout(ctx context.Context, userID int64) (int64, error) {
	ctx, span := cs.tracer.Start(ctx, "Checkout")
	defer span.End()

	items, err := cs.repository.GetItemsByUserID(ctx, uint64(userID))
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, model.ErrCartNotFound
	}

	lomsItems := toDtoItems(items)

	orderID, err := cs.lomsClient.OrderCreate(ctx, userID, lomsItems)
	if err != nil {
		return 0, err
	}

	if err := cs.repository.DeleteItemsByUserID(ctx, uint64(userID)); err != nil {
		logger.ErrorwCtx(ctx, "delete items by user id", "error", err)
		return 0, err
	}

	return orderID, nil
}

func toDtoItems(items []model.Item) []loms.Item {
	lomsItems := make([]loms.Item, 0, len(items))
	for _, it := range items {
		lomsItems = append(lomsItems, loms.Item{
			Sku:   int64(it.SkuID),  // #nosec G115
			Count: uint32(it.Count), // #nosec G115
		})
	}

	return lomsItems
}
