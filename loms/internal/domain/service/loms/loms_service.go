package loms_service

import (
	"context"
	"errors"
	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
	"route256/loms/internal/infra/kafka"
	"route256/loms/internal/infra/tracing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:generate minimock -i OrderRepository -o ./minimock/order_repository_mock.go -n OrderRepositoryMock -p loms_service_test
type OrderRepository interface {
	Get(ctx context.Context, id int64) (dao.Order, error)
	GetForUpdate(ctx context.Context, id int64) (dao.Order, error)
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

type TxManager interface {
	WithReadCommitted(ctx context.Context, fn func(ctx context.Context) error) error
	WithRepeatableRead(ctx context.Context, fn func(ctx context.Context) error) error
}

type Publisher interface {
	Publish(ctx context.Context, ev kafka.OrderEvent)
	PublishSlice(ctx context.Context, ev []kafka.OrderEvent)
	Close() error
}

type LomsService struct {
	orderRepository OrderRepository
	stockRepository StocksRepository
	txManager       TxManager
	tracer          tracing.Tracer
	publisher       Publisher
}

func NewLomsService(orderRepository OrderRepository, stockRepository StocksRepository, tx TxManager, tracer tracing.Tracer, pub Publisher) *LomsService {
	return &LomsService{
		orderRepository: orderRepository,
		stockRepository: stockRepository,
		txManager:       tx,
		tracer:          tracer,
		publisher:       pub,
	}
}

func (l LomsService) CreateOrder(ctx context.Context, userID int64, items []dao.Item) (int64, error) {
	ctx, span := l.tracer.Start(ctx, "CreateOrder")
	defer span.End()

	var (
		newID      int64
		reserveErr error
		events     []kafka.OrderEvent
	)
	err := l.txManager.WithReadCommitted(ctx, func(ctx context.Context) error {
		insertedOrder, err := l.orderRepository.Insert(ctx, dao.Order{
			UserID: userID, Status: dao.OrderStatusNew, Items: items,
		})
		if err != nil {
			return status.Error(codes.Internal, "internal error")
		}
		events = append(events, kafka.OrderEvent{
			OrderID: insertedOrder.ID,
			Status:  insertedOrder.Status.String(),
			Moment:  time.Now().UTC(),
		})

		if e := l.stockRepository.Reserve(ctx, items); e != nil {
			if errors.Is(e, repository.ErrStockLimitIsNotEnough) {
				reserveErr = e
				updatedOrder, er := l.orderRepository.UpdateStatusByID(ctx, insertedOrder.ID, insertedOrder.Status, dao.OrderStatusFailed)
				if er != nil {
					return er
				}
				events = append(events, kafka.OrderEvent{
					OrderID: updatedOrder.ID,
					Status:  updatedOrder.Status.String(),
					Moment:  time.Now().UTC(),
				})
				return nil
			}
			return e
		}

		ord, err := l.orderRepository.UpdateStatusByID(ctx, insertedOrder.ID, insertedOrder.Status, dao.OrderStatusAwaitingPayment)
		if err != nil {
			return status.Error(codes.Internal, "internal error")
		}
		events = append(events, kafka.OrderEvent{
			OrderID: ord.ID,
			Status:  ord.Status.String(),
			Moment:  time.Now().UTC(),
		})

		newID = ord.ID
		return nil
	})
	if err != nil {
		return 0, err
	}

	l.publisher.PublishSlice(ctx, events)

	if reserveErr != nil {
		return 0, reserveErr
	}
	return newID, nil
}

func (l LomsService) GetOrderInfo(ctx context.Context, orderID int64) (dao.Order, error) {
	ctx, span := l.tracer.Start(ctx, "GetOrderInfo")
	defer span.End()

	order, err := l.orderRepository.Get(ctx, orderID)
	if err != nil {
		return dao.Order{}, err
	}

	return order, nil
}

func (l LomsService) PayOrder(ctx context.Context, orderID int64) error {
	ctx, span := l.tracer.Start(ctx, "PayOrder")
	defer span.End()

	var event kafka.OrderEvent
	err := l.txManager.WithReadCommitted(ctx, func(ctx context.Context) error {
		order, err := l.orderRepository.GetForUpdate(ctx, orderID)
		if err != nil {
			return err
		}
		if order.Status == dao.OrderStatusPaid {
			return nil
		}
		if order.Status != dao.OrderStatusAwaitingPayment {
			return ErrOrderIsNotAwaitingPayment
		}

		if e := l.stockRepository.Apply(ctx, order.Items); e != nil {
			return e
		}
		updatedOrder, err := l.orderRepository.UpdateStatusByID(ctx, order.ID, order.Status, dao.OrderStatusPaid)
		event = kafka.OrderEvent{
			OrderID: updatedOrder.ID,
			Status:  updatedOrder.Status.String(),
			Moment:  time.Now().UTC(),
		}
		return err
	})

	if err == nil {
		l.publisher.Publish(ctx, event)
	}

	return err
}

func (l LomsService) CancelOrder(ctx context.Context, orderID int64) error {
	ctx, span := l.tracer.Start(ctx, "CancelOrder")
	defer span.End()

	var event kafka.OrderEvent
	err := l.txManager.WithReadCommitted(ctx, func(ctx context.Context) error {
		order, err := l.orderRepository.GetForUpdate(ctx, orderID)
		if err != nil {
			return err
		}
		if order.Status == dao.OrderStatusCancelled {
			return nil
		}
		if order.Status != dao.OrderStatusAwaitingPayment {
			return ErrOrderIsNotAwaitingPayment
		}

		updatedOrder, err := l.orderRepository.UpdateStatusByID(ctx, order.ID, order.Status, dao.OrderStatusCancelled)
		if err != nil {
			return err
		}
		event = kafka.OrderEvent{
			OrderID: updatedOrder.ID,
			Status:  updatedOrder.Status.String(),
			Moment:  time.Now().UTC(),
		}
		return l.stockRepository.Cancel(ctx, order.Items)
	})
	if err == nil {
		l.publisher.Publish(ctx, event)
	}
	return err
}

func (l LomsService) GetStockInfo(ctx context.Context, skuID int64) (uint32, error) {
	ctx, span := l.tracer.Start(ctx, "GetStockInfo")
	defer span.End()

	stock, err := l.stockRepository.GetByID(ctx, skuID)
	if err != nil {
		return 0, err
	}

	avail := int64(stock.TotalCount) - int64(stock.ReservedCount)
	if avail < 0 {
		return 0, nil
	}

	return uint32(avail), nil // #nosec G115
}
