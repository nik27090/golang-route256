package stock_repository

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/domain/repository"
	"route256/loms/internal/infra/logger"
	"sync"
)

//go:embed assets/stock-data.json
var embeddedFS embed.FS

type StocksRepository struct {
	mu   sync.RWMutex
	data map[int64]model.Stock // stockID -> Stock
}

func newStocksRepository() *StocksRepository {
	return &StocksRepository{
		data: make(map[int64]model.Stock),
	}
}

func (repo *StocksRepository) loadFromReader(rd io.Reader) error {
	var stocks []model.Stock
	if err := json.NewDecoder(rd).Decode(&stocks); err != nil {
		return fmt.Errorf("decode stocks: %w", err)
	}
	repo.data = make(map[int64]model.Stock, len(stocks))
	for _, s := range stocks {
		repo.data[s.SkuID] = s
	}
	return nil
}

func NewStocksRepository() (*StocksRepository, error) {
	f, err := embeddedFS.Open("assets/stock-data.json")
	if err != nil {
		return nil, fmt.Errorf("open embedded stock-data.json: %w", err)
	}
	defer f.Close()

	r := newStocksRepository()
	if err := r.loadFromReader(f); err != nil {
		return nil, err
	}
	return r, nil
}

func (repo *StocksRepository) GetByID(_ context.Context, id int64) (model.Stock, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	stock, ok := repo.data[id]
	if !ok {
		logger.Infow("Stock with id %d not found", id)
		return model.Stock{}, repository.ErrNotFound
	}
	return stock, nil
}

func (repo *StocksRepository) Update(ctx context.Context, newStock model.Stock) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	_, ok := repo.data[newStock.SkuID]
	if !ok {
		logger.InfowCtx(ctx, "Stock not found", "stockID", newStock.SkuID)
		return repository.ErrNotFound
	}
	repo.data[newStock.SkuID] = newStock
	return nil
}

func (repo *StocksRepository) Reserve(ctx context.Context, items []model.Item) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, item := range items {
		stock, ok := repo.data[item.SkuID]
		if !ok {
			return repository.ErrNotFound
		}
		available := stock.TotalCount - stock.ReservedCount
		if available < item.Count {
			logger.InfowCtx(ctx, "Stock is not enough")
			return repository.ErrStockLimitIsNotEnough
		}
	}

	for _, item := range items {
		stock := repo.data[item.SkuID]
		stock.ReservedCount += item.Count
		repo.data[item.SkuID] = stock
	}

	return nil
}

func (repo *StocksRepository) Apply(_ context.Context, items []model.Item) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, item := range items {
		stock, ok := repo.data[item.SkuID]
		if !ok {
			return repository.ErrNotFound
		}
		stock.ReservedCount -= item.Count
		stock.TotalCount -= item.Count
		repo.data[item.SkuID] = stock
	}

	return nil
}

func (repo *StocksRepository) Cancel(_ context.Context, items []model.Item) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, item := range items {
		stock, ok := repo.data[item.SkuID]
		if !ok {
			return repository.ErrNotFound
		}
		stock.ReservedCount -= item.Count
		repo.data[item.SkuID] = stock
	}

	return nil
}
