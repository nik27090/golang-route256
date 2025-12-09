package order_repository

import (
	"context"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/domain/repository"
	"route256/loms/internal/infra/logger"
	"sort"
	"sync"
)

type OrderRepository struct {
	mu     sync.RWMutex
	data   map[int64]model.Order // orderID -> Order
	nextID int64
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		data:   make(map[int64]model.Order),
		nextID: 1,
	}
}

func (r *OrderRepository) Get(ctx context.Context, id int64) (model.Order, error) {
	return r.GetForUpdate(ctx, id)
}

func (r *OrderRepository) GetForUpdate(ctx context.Context, id int64) (model.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.data[id]
	if !ok {
		logger.InfowCtx(ctx, "Order not found", "orderID", id)
		return model.Order{}, repository.ErrNotFound
	}
	sort.Slice(order.Items, func(i, j int) bool { return order.Items[i].SkuID < order.Items[j].SkuID })

	return order, nil
}

func (r *OrderRepository) Insert(ctx context.Context, order model.Order) (model.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	order.ID = r.nextID
	r.nextID++

	if _, ok := r.data[order.ID]; ok {
		logger.WarnwCtx(ctx, "Order duplicate", "orderID", order.ID)
		return model.Order{}, repository.ErrDuplicate
	}
	r.data[order.ID] = order

	return order, nil
}

func (r *OrderRepository) UpdateStatusByID(ctx context.Context, id int64, oldStatus model.OrderStatus, newStatus model.OrderStatus) (model.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	order, ok := r.data[id]
	if !ok {
		logger.InfowCtx(ctx, "Order not found", "orderID", id)
		return model.Order{}, repository.ErrNotFound
	}

	if order.Status != oldStatus {
		logger.InfowCtx(ctx, "Order is not in right state", "orderID", id, "orderStatus", oldStatus)
		return model.Order{}, repository.ErrNotCorrectState
	}

	order.Status = newStatus
	r.data[id] = order

	return order, nil
}
