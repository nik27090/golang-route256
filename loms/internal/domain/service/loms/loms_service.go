package loms_service

import (
	"context"
	"route256/loms/internal/domain/dao"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:generate minimock -i OrderRepository -o ./minimock/order_repository_mock.go -n OrderRepositoryMock -p loms_service_test
type OrderRepository interface {
	Get(ctx context.Context, id int64) (dao.Order, error)
	Insert(ctx context.Context, order dao.Order) (dao.Order, error)
	UpdateStatusByID(ctx context.Context, id int64, oldStatus dao.OrderStatus, newStatus dao.OrderStatus) (dao.Order, error)
}

//go:generate minimock -i StocksRepository -o ./minimock/stocks_repository_mock.go -n StocksRepositoryMock -p loms_service_test
type StocksRepository interface {
	GetByID(ctx context.Context, id int64) (dao.Stock, error)
	Update(ctx context.Context, stock dao.Stock) error

	Reserve(ctx context.Context, items []dao.Item) error
	Apply(ctx context.Context, items []dao.Item) error
	Cancel(ctx context.Context, items []dao.Item) error
}

type LomsService struct {
	orderRepository OrderRepository
	stockRepository StocksRepository
}

func NewLomsService(orderRepository OrderRepository, stockRepository StocksRepository) *LomsService {
	return &LomsService{
		orderRepository: orderRepository,
		stockRepository: stockRepository,
	}
}

func (l LomsService) CreateOrder(ctx context.Context, userID int64, items []dao.Item) (int64, error) {
	insertedOrder, err := l.orderRepository.Insert(ctx, dao.Order{
		UserID: userID,
		Status: dao.OrderStatusNew,
		Items:  items,
	})
	if err != nil {
		return 0, status.Error(codes.Internal, "internal error")
	}

	err = l.stockRepository.Reserve(ctx, items)
	if err != nil {
		_, err2 := l.orderRepository.UpdateStatusByID(ctx, insertedOrder.ID, insertedOrder.Status, dao.OrderStatusFailed)
		if err2 != nil {
			return 0, err2
		}
		return 0, err
	}

	order, err := l.orderRepository.UpdateStatusByID(ctx, insertedOrder.ID, insertedOrder.Status, dao.OrderStatusAwaitingPayment)
	if err != nil {
		return 0, status.Error(codes.Internal, "internal error")
	}

	return order.ID, nil
}

func (l LomsService) GetOrderInfo(ctx context.Context, orderID int64) (dao.Order, error) {
	order, err := l.orderRepository.Get(ctx, orderID)
	if err != nil {
		return dao.Order{}, err
	}

	return order, nil
}

func (l LomsService) PayOrder(ctx context.Context, orderID int64) error {
	order, err := l.orderRepository.Get(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status == dao.OrderStatusPaid {
		return nil
	}

	if order.Status != dao.OrderStatusAwaitingPayment {
		return ErrOrderIsNotAwaitingPayment
	}

	err = l.stockRepository.Apply(ctx, order.Items)
	if err != nil {
		return err
	}

	order, err = l.orderRepository.UpdateStatusByID(ctx, order.ID, order.Status, dao.OrderStatusPaid)
	if err != nil {
		return err
	}

	return nil
}

func (l LomsService) CancelOrder(ctx context.Context, orderID int64) error {
	order, err := l.orderRepository.Get(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status == dao.OrderStatusCancelled {
		return nil
	}

	if order.Status == dao.OrderStatusAwaitingPayment {
		order, err = l.orderRepository.UpdateStatusByID(ctx, order.ID, order.Status, dao.OrderStatusCancelled)
		if err != nil {
			return nil
		}

		err = l.stockRepository.Cancel(ctx, order.Items)
		if err != nil {
			return err
		}
	} else {
		return ErrOrderIsNotAwaitingPayment
	}

	return nil
}

func (l LomsService) GetStockInfo(ctx context.Context, skuID int64) (uint32, error) {
	stock, err := l.stockRepository.GetByID(ctx, skuID)
	if err != nil {
		return 0, err
	}

	return stock.TotalCount - stock.ReservedCount, nil
}
