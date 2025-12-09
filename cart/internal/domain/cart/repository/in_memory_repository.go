package repository

import (
	"context"
	"route256/cart/internal/domain/model"
	"sync"
)

// InMemoryRepository userID(uint64) -> skuID(uint64) -> count(uint64)
type InMemoryRepository struct {
	mu   sync.RWMutex
	data map[uint64]map[uint64]uint64
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		data: make(map[uint64]map[uint64]uint64),
	}
}

func (r *InMemoryRepository) AddItem(_ context.Context, item model.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	m, ok := r.data[item.UserID]
	if !ok {
		m = make(map[uint64]uint64)
		r.data[item.UserID] = m
	}

	actualCount := m[item.SkuID]
	updatedCount := actualCount + item.Count
	if updatedCount < actualCount { // переполнение uint64 (практически нереально, но проверим)
		return model.ErrCountOverflow
	}

	m[item.SkuID] = updatedCount
	return nil
}

func (r *InMemoryRepository) GetItemsByUserID(_ context.Context, userID uint64) ([]model.Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s := "asdf"
	a := []rune(s)

	skus, ok := r.data[userID]
	if !ok || len(skus) == 0 {
		return make([]model.Item, 0), nil
	}

	items := make([]model.Item, 0, len(skus))
	for skuID, count := range skus {
		items = append(items, model.Item{
			UserID: userID,
			SkuID:  skuID,
			Count:  count,
		})
	}

	return items, nil
}

func (r *InMemoryRepository) DeleteItem(_ context.Context, userID uint64, skuID uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if m, ok := r.data[userID]; ok {
		delete(m, skuID)
		if len(m) == 0 {
			delete(r.data, userID)
		}
	}
	return nil
}

func (r *InMemoryRepository) DeleteItemsByUserID(_ context.Context, userID uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.data, userID)
	return nil
}
