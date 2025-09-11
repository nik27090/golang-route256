package repository

import (
	"context"
	"log"
	"route256/loms/internal/domain/dao"
	"sync"
)

type OrderRepositoryInterface interface {
	Get(ctx context.Context, id int64) (dao.Order, error)
	Insert(ctx context.Context, order dao.Order) (dao.Order, error)
	UpdateStatusByID(ctx context.Context, id int64, oldStatus dao.OrderStatus, newStatus dao.OrderStatus) (dao.Order, error)
}

type orderRepository struct {
	mu     sync.RWMutex
	data   map[int64]dao.Order // orderID -> Order
	nextID int64
}

func NewOrderRepository() OrderRepositoryInterface {
	return &orderRepository{
		data:   make(map[int64]dao.Order),
		nextID: 1,
	}
}

func (r *orderRepository) Get(_ context.Context, id int64) (dao.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.data[id]
	if !ok {
		log.Printf("Order with id %d not found", id)
		return dao.Order{}, ErrNotFound
	}

	return order, nil
}

func (r *orderRepository) Insert(_ context.Context, order dao.Order) (dao.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	order.ID = r.nextID
	r.nextID++

	if _, ok := r.data[order.ID]; ok {
		log.Printf("Order with id %d is duplicate", order.ID)
		return dao.Order{}, ErrDuplicate
	}
	r.data[order.ID] = order

	return order, nil
}

func (r *orderRepository) UpdateStatusByID(_ context.Context, id int64, oldStatus dao.OrderStatus, newStatus dao.OrderStatus) (dao.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	order, ok := r.data[id]
	if !ok {
		log.Printf("Order with id %d not found", id)
		return dao.Order{}, ErrNotFound
	}

	if order.Status != oldStatus {
		log.Printf("Order with id %d is not in %s state", id, oldStatus)
		return dao.Order{}, ErrNotCorrectState
	}

	order.Status = newStatus
	r.data[id] = order

	return order, nil
}
