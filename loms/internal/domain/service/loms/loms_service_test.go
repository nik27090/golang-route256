package loms_service_test

import (
	"context"
	"route256/loms/internal/domain/repository"
	loms_service "route256/loms/internal/domain/service/loms"
	loms_service_test "route256/loms/internal/domain/service/loms/minimock"
	postgres "route256/loms/internal/infra/db"
	"route256/loms/internal/infra/tracing"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"route256/loms/internal/domain/dao"
)

type suite struct {
	t   *testing.T
	mc  *minimock.Controller
	or  *loms_service_test.OrderRepositoryMock
	sr  *loms_service_test.StocksRepositoryMock
	sut *loms_service.LomsService
}

func newSuite(t *testing.T) *suite {
	t.Helper()
	mc := minimock.NewController(t)

	tm := postgres.NoopTxManager{}
	or := loms_service_test.NewOrderRepositoryMock(mc)
	sr := loms_service_test.NewStocksRepositoryMock(mc)
	tracer := tracing.NewNoop().Tracer
	pub := nopPublisher{}
	sut := loms_service.NewLomsService(or, sr, tm, tracer, pub)

	return &suite{
		t:   t,
		mc:  mc,
		or:  or,
		sr:  sr,
		sut: sut,
	}
}

func TestLomsService_CreateOrder(t *testing.T) {
	t.Parallel()

	t.Run("OK", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)

		ctx := minimock.AnyContext
		order := dao.Order{ID: 10, UserID: 7, Status: "new", Items: []dao.Item{{SkuID: 2, Count: 1}, {SkuID: 1, Count: 3}}}

		s.or.InsertMock.
			Expect(ctx, dao.Order{UserID: order.UserID, Status: dao.OrderStatusNew, Items: order.Items}).
			Return(order, nil)

		s.sr.ReserveMock.
			Expect(ctx, order.Items).
			Return(nil)

		s.or.UpdateStatusByIDMock.
			Expect(ctx, order.ID, dao.OrderStatusNew, dao.OrderStatusAwaitingPayment).
			Return(dao.Order{ID: order.ID, UserID: order.UserID, Status: dao.OrderStatusAwaitingPayment}, nil)

		id, err := s.sut.CreateOrder(context.Background(), 7, order.Items)
		require.NoError(t, err)
		assert.EqualValues(t, 10, id)
	})

	t.Run("Stock not found", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		order := dao.Order{ID: 10, UserID: 7, Status: dao.OrderStatusNew, Items: []dao.Item{{SkuID: 100, Count: 1}}}

		s.or.InsertMock.
			Expect(ctx, dao.Order{UserID: order.UserID, Status: dao.OrderStatusNew, Items: order.Items}).
			Return(order, nil)

		s.sr.ReserveMock.
			Expect(ctx, order.Items).
			Return(repository.ErrNotFound)

		id, err := s.sut.CreateOrder(context.Background(), order.UserID, order.Items)
		assert.Error(t, err)
		assert.Equal(t, repository.ErrNotFound, err)
		assert.EqualValues(t, 0, id)
	})

	t.Run("Insufficient stock", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		order := dao.Order{ID: 77, UserID: 7, Status: dao.OrderStatusNew, Items: []dao.Item{{SkuID: 1, Count: 999}}}

		s.or.InsertMock.
			Expect(ctx, dao.Order{UserID: order.UserID, Status: dao.OrderStatusNew, Items: order.Items}).
			Return(order, nil)

		s.sr.ReserveMock.
			Expect(ctx, order.Items).
			Return(repository.ErrStockLimitIsNotEnough)

		s.or.UpdateStatusByIDMock.
			Expect(ctx, order.ID, dao.OrderStatusNew, dao.OrderStatusFailed).
			Return(dao.Order{ID: order.ID, UserID: order.UserID, Status: dao.OrderStatusFailed}, nil)

		id, err := s.sut.CreateOrder(context.Background(), order.UserID, order.Items)
		assert.Error(t, err)
		assert.Equal(t, repository.ErrStockLimitIsNotEnough, err)
		assert.EqualValues(t, 0, id)
	})
}

func TestLomsService_OrderPay(t *testing.T) {
	t.Parallel()
	t.Run("OK", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		order := dao.Order{ID: 77, UserID: 7, Status: dao.OrderStatusAwaitingPayment, Items: []dao.Item{{SkuID: 1, Count: 999}}}

		s.or.GetForUpdateMock.
			Expect(ctx, order.ID).
			Return(order, nil)

		s.sr.ApplyMock.Expect(ctx, order.Items).Return(nil)

		s.or.UpdateStatusByIDMock.
			Expect(ctx, order.ID, dao.OrderStatusAwaitingPayment, dao.OrderStatusPaid).
			Return(dao.Order{ID: order.ID, UserID: order.UserID, Status: dao.OrderStatusPaid}, nil)

		err := s.sut.PayOrder(context.Background(), order.ID)
		require.NoError(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		orderID := int64(1)

		s.or.GetForUpdateMock.
			Expect(ctx, orderID).
			Return(dao.Order{}, repository.ErrNotFound)

		err := s.sut.PayOrder(context.Background(), orderID)
		require.Error(t, err)
		assert.Equal(t, repository.ErrNotFound, err)
	})

	t.Run("invalid status", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		orderID := int64(1)

		s.or.GetForUpdateMock.
			Expect(ctx, orderID).
			Return(dao.Order{ID: orderID, Status: dao.OrderStatusNew}, nil)

		err := s.sut.PayOrder(context.Background(), orderID)
		require.Error(t, err)
		assert.Equal(t, loms_service.ErrOrderIsNotAwaitingPayment, err)
	})

	t.Run("already paid", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		orderID := int64(1)

		s.or.GetForUpdateMock.
			Expect(ctx, orderID).
			Return(dao.Order{ID: orderID, Status: dao.OrderStatusPaid}, nil)

		err := s.sut.PayOrder(context.Background(), orderID)
		require.NoError(t, err)
	})
}

func TestServer_OrderCancel_Awaiting_OK(t *testing.T) {
	t.Parallel()

	t.Run("OK idempotent", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		order := dao.Order{ID: 10, Status: dao.OrderStatusCancelled, Items: []dao.Item{{SkuID: 5, Count: 3}}}

		s.or.GetForUpdateMock.
			Expect(ctx, int64(10)).
			Return(order, nil)

		err := s.sut.CancelOrder(context.Background(), order.ID)
		require.NoError(t, err)
	})

	t.Run("OK awaiting", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		order := dao.Order{ID: 10, Status: dao.OrderStatusAwaitingPayment, Items: []dao.Item{{SkuID: 5, Count: 3}}}

		s.or.GetForUpdateMock.
			Expect(ctx, order.ID).
			Return(order, nil)

		s.or.UpdateStatusByIDMock.
			Expect(ctx, order.ID, dao.OrderStatusAwaitingPayment, dao.OrderStatusCancelled).
			Return(dao.Order{ID: order.ID, Status: dao.OrderStatusCancelled, Items: order.Items}, nil)

		s.sr.CancelMock.
			Expect(ctx, order.Items).
			Return(nil)

		err := s.sut.CancelOrder(context.Background(), order.ID)
		require.NoError(t, err)
	})

	t.Run("Invalid status", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		order := dao.Order{ID: 10, Status: dao.OrderStatusNew, Items: []dao.Item{{SkuID: 5, Count: 3}}}

		s.or.GetForUpdateMock.
			Expect(ctx, order.ID).
			Return(order, nil)

		err := s.sut.CancelOrder(context.Background(), order.ID)
		require.Error(t, err)
		assert.Equal(t, loms_service.ErrOrderIsNotAwaitingPayment, err)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		s := newSuite(t)
		ctx := minimock.AnyContext
		orderID := int64(1)

		s.or.GetForUpdateMock.
			Expect(ctx, orderID).
			Return(dao.Order{}, repository.ErrNotFound)

		err := s.sut.CancelOrder(context.Background(), orderID)
		require.Error(t, err)
		assert.Equal(t, repository.ErrNotFound, err)
	})
}
