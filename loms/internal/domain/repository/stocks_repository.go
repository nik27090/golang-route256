package repository

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"route256/loms/internal/domain/dao"
	"sync"
)

type StocksRepositoryInterface interface {
	GetByID(ctx context.Context, id int64) (dao.Stock, error)
	Update(ctx context.Context, stock dao.Stock) error

	Reserve(ctx context.Context, items []dao.Item) error
	Apply(ctx context.Context, items []dao.Item) error
	Cancel(ctx context.Context, items []dao.Item) error
}

//go:embed assets/stock-data.json
var embeddedFS embed.FS

type stocksRepository struct {
	mu   sync.RWMutex
	data map[int64]dao.Stock // stockID -> Stock
}

func newStocksRepository() *stocksRepository {
	return &stocksRepository{
		data: make(map[int64]dao.Stock),
	}
}

func (repo *stocksRepository) loadFromReader(rd io.Reader) error {
	var stocks []dao.Stock
	if err := json.NewDecoder(rd).Decode(&stocks); err != nil {
		return fmt.Errorf("decode stocks: %w", err)
	}
	repo.data = make(map[int64]dao.Stock, len(stocks))
	for _, s := range stocks {
		repo.data[s.SkuID] = s
	}
	return nil
}

func NewStocksRepository() (StocksRepositoryInterface, error) {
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

func (repo *stocksRepository) GetByID(_ context.Context, id int64) (dao.Stock, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	stock, ok := repo.data[id]
	if !ok {
		log.Printf("Stock with id %d not found", id)
		return dao.Stock{}, ErrNotFound
	}
	return stock, nil
}

func (repo *stocksRepository) Update(_ context.Context, newStock dao.Stock) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	_, ok := repo.data[newStock.SkuID]
	if !ok {
		log.Printf("Stock with id %d not found", newStock.SkuID)
		return ErrNotFound
	}
	repo.data[newStock.SkuID] = newStock
	return nil
}

func (repo *stocksRepository) Reserve(_ context.Context, items []dao.Item) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, item := range items {
		stock, ok := repo.data[item.SkuID]
		if !ok {
			return ErrNotFound
		}
		available := stock.TotalCount - stock.ReservedCount
		if available < item.Count {
			log.Printf("Stock with id %d is not enough", item.SkuID)
			return ErrStockLimitIsNotEnough
		}
	}

	for _, item := range items {
		stock := repo.data[item.SkuID]
		stock.ReservedCount += item.Count
		repo.data[item.SkuID] = stock
	}

	return nil
}

func (repo *stocksRepository) Apply(_ context.Context, items []dao.Item) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, item := range items {
		stock, ok := repo.data[item.SkuID]
		if !ok {
			return ErrNotFound
		}
		stock.ReservedCount -= item.Count
		stock.TotalCount -= item.Count
		repo.data[item.SkuID] = stock
	}

	return nil
}

func (repo *stocksRepository) Cancel(_ context.Context, items []dao.Item) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, item := range items {
		stock, ok := repo.data[item.SkuID]
		if !ok {
			return ErrNotFound
		}
		stock.ReservedCount -= item.Count
		repo.data[item.SkuID] = stock
	}

	return nil
}
