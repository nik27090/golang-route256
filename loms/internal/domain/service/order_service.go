package service

import (
	"context"
	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
)

//go:generate minimock -i OrderServiceInterface -o ./minimock/order_service_interface_mock.go -n OrderServiceInterfaceMock -p grpc_test
type OrderServiceInterface interface {
	CreateOrder(ctx context.Context, userID int64, items []dao.Item) (dao.Order, error)
	GetOrder(ctx context.Context, orderID int64) (dao.Order, error)
	SetStatus(ctx context.Context, orderID int64, oldStatus dao.OrderStatus, newStatus dao.OrderStatus) (dao.Order, error) //(new | awaiting payment | failed | paid | cancelled)
}

type orderService struct {
	orderRepository repository.OrderRepositoryInterface
}

func NewOrderService(orderRepository repository.OrderRepositoryInterface) OrderServiceInterface {
	return &orderService{
		orderRepository: orderRepository,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, userID int64, items []dao.Item) (dao.Order, error) {
	insertedOrder, err := s.orderRepository.Insert(ctx, dao.Order{
		UserID: userID,
		Status: dao.OrderStatusNew,
		Items:  items,
	})
	if err != nil {
		return dao.Order{}, err
	}
	return insertedOrder, nil
}

func (s *orderService) GetOrder(ctx context.Context, orderID int64) (dao.Order, error) {
	return s.orderRepository.Get(ctx, orderID)
}

func (s *orderService) SetStatus(ctx context.Context, orderID int64, oldStatus dao.OrderStatus, newStatus dao.OrderStatus) (dao.Order, error) {
	return s.orderRepository.UpdateStatusByID(ctx, orderID, oldStatus, newStatus)
}
