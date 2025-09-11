package grpc_test

import (
	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
	"route256/loms/pkg/api/loms/v1"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/context"

	"github.com/gojuno/minimock/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"route256/loms/internal/app/grpc"
	grpc_test "route256/loms/internal/domain/service/minimock"
)

type suite struct {
	t         *testing.T
	mc        *minimock.Controller
	orderMock *grpc_test.OrderServiceInterfaceMock
	stockMock *grpc_test.StocksServiceInterfaceMock
	server    *grpc.Server
}

func newSuite(t *testing.T) *suite {
	t.Helper()
	mc := minimock.NewController(t)

	om := grpc_test.NewOrderServiceInterfaceMock(mc)
	sm := grpc_test.NewStocksServiceInterfaceMock(mc)

	s := grpc.NewServer(om, sm)

	return &suite{
		t:         t,
		mc:        mc,
		orderMock: om,
		stockMock: sm,
		server:    s,
	}
}

func grpcCode(err error) codes.Code {
	if err == nil {
		return codes.OK
	}
	return status.Code(err)
}

func TestServer_OrderCreate(t *testing.T) {
	t.Parallel()

	t.Run("OK", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		req := &loms.OrderCreateRequest{
			UserId: 7,
			Items: []*loms.Item{
				{Sku: 2, Count: 1},
				{Sku: 1, Count: 3},
			},
		}

		td.orderMock.CreateOrderMock.
			Expect(context.Background(), int64(7), []dao.Item{{SkuID: 2, Count: 1}, {SkuID: 1, Count: 3}}).
			Return(dao.Order{ID: 10, UserID: 7, Status: "new", Items: []dao.Item{{SkuID: 2, Count: 1}, {SkuID: 1, Count: 3}}}, nil)

		td.stockMock.CreateReserveMock.
			Expect(context.Background(), []dao.Item{{SkuID: 2, Count: 1}, {SkuID: 1, Count: 3}}).
			Return(nil)

		td.orderMock.SetStatusMock.
			Expect(context.Background(), int64(10), "new", "awaiting payment").
			Return(dao.Order{ID: 10, UserID: 7, Status: "awaiting payment"}, nil)

		resp, err := td.server.OrderCreate(context.Background(), req)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.EqualValues(t, 10, resp.OrderId)
	})

	t.Run("Stock not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		req := &loms.OrderCreateRequest{
			UserId: 42,
			Items:  []*loms.Item{{Sku: 100, Count: 1}},
		}

		td.orderMock.CreateOrderMock.
			Expect(context.Background(), int64(42), []dao.Item{{SkuID: 100, Count: 1}}).
			Return(dao.Order{ID: 111, UserID: 42, Status: "new", Items: []dao.Item{{SkuID: 100, Count: 1}}}, nil)

		td.stockMock.CreateReserveMock.
			Expect(context.Background(), []dao.Item{{SkuID: 100, Count: 1}}).
			Return(repository.ErrNotFound)

		td.orderMock.SetStatusMock.
			Expect(context.Background(), int64(111), "new", "failed").
			Return(dao.Order{ID: 111, UserID: 42, Status: "failed"}, nil)

		resp, err := td.server.OrderCreate(context.Background(), req)
		require.Nil(t, resp)
		assert.Equal(t, codes.FailedPrecondition, grpcCode(err))
	})

	t.Run("Insufficient stock", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		req := &loms.OrderCreateRequest{
			UserId: 5,
			Items:  []*loms.Item{{Sku: 1, Count: 999}},
		}

		td.orderMock.CreateOrderMock.
			Expect(context.Background(), int64(5), []dao.Item{{SkuID: 1, Count: 999}}).
			Return(dao.Order{ID: 77, UserID: 5, Status: "new", Items: []dao.Item{{SkuID: 1, Count: 999}}}, nil)

		td.stockMock.CreateReserveMock.
			Expect(context.Background(), []dao.Item{{SkuID: 1, Count: 999}}).
			Return(repository.ErrStockLimitIsNotEnough)

		td.orderMock.SetStatusMock.
			Expect(context.Background(), int64(77), "new", "failed").
			Return(dao.Order{ID: 77, UserID: 5, Status: "failed"}, nil)

		resp, err := td.server.OrderCreate(context.Background(), req)
		require.Nil(t, resp)
		assert.Equal(t, codes.FailedPrecondition, grpcCode(err))
	})
}

func TestServer_OrderInfo(t *testing.T) {
	t.Parallel()

	t.Run("OK sorted", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(999)).
			Return(dao.Order{
				ID:     999,
				UserID: 1,
				Status: "awaiting payment",
				Items:  []dao.Item{{SkuID: 3, Count: 1}, {SkuID: 1, Count: 2}, {SkuID: 2, Count: 7}},
			}, nil)

		resp, err := td.server.OrderInfo(context.Background(), &loms.OrderInfoRequest{OrderId: 999})
		require.NoError(t, err)
		require.NotNil(t, resp)

		assert.EqualValues(t, 1, resp.UserId)
		assert.Equal(t, "awaiting payment", resp.Status)

		require.Len(t, resp.Items, 3)
		assert.EqualValues(t, 1, resp.Items[0].Sku)
		assert.EqualValues(t, 2, resp.Items[1].Sku)
		assert.EqualValues(t, 3, resp.Items[2].Sku)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(123)).
			Return(dao.Order{}, repository.ErrNotFound)

		resp, err := td.server.OrderInfo(context.Background(), &loms.OrderInfoRequest{OrderId: 123})
		require.Nil(t, resp)
		assert.Equal(t, codes.NotFound, grpcCode(err))
	})
}

func TestServer_OrderPay(t *testing.T) {
	t.Parallel()
	t.Run("OK", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		order := dao.Order{
			ID:     50,
			UserID: 7,
			Status: "awaiting payment",
			Items:  []dao.Item{{SkuID: 10, Count: 2}},
		}

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(50)).
			Return(order, nil)

		td.stockMock.ApplyReserveMock.
			Expect(context.Background(), []dao.Item{{SkuID: 10, Count: 2}}).
			Return(nil)

		td.orderMock.SetStatusMock.
			Expect(context.Background(), int64(50), "awaiting payment", "paid").
			Return(dao.Order{ID: 50, UserID: 7, Status: "paid"}, nil)

		resp, err := td.server.OrderPay(context.Background(), &loms.OrderPayRequest{OrderId: 50})
		require.NoError(t, err)
		require.NotNil(t, resp)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(1)).
			Return(dao.Order{}, repository.ErrNotFound)

		resp, err := td.server.OrderPay(context.Background(), &loms.OrderPayRequest{OrderId: 1})
		require.Nil(t, resp)
		assert.Equal(t, codes.NotFound, grpcCode(err))
	})

	t.Run("invalid status", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(2)).
			Return(dao.Order{ID: 2, Status: "new"}, nil)

		resp, err := td.server.OrderPay(context.Background(), &loms.OrderPayRequest{OrderId: 2})
		require.Nil(t, resp)
		assert.Equal(t, codes.FailedPrecondition, grpcCode(err))
	})

	t.Run("already paid", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		order := dao.Order{
			ID:     50,
			UserID: 7,
			Status: "paid",
			Items:  []dao.Item{{SkuID: 10, Count: 2}},
		}

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(50)).
			Return(order, nil)

		resp, err := td.server.OrderPay(context.Background(), &loms.OrderPayRequest{OrderId: 50})
		require.NoError(t, err)
		require.NotNil(t, resp)
	})
}

func TestServer_StocksInfo(t *testing.T) {
	t.Parallel()
	t.Run("OK", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.stockMock.GetStockBySkuIDMock.
			Expect(context.Background(), int64(123)).
			Return(dao.Stock{SkuID: 123, TotalCount: 100, ReservedCount: 30}, nil)

		resp, err := td.server.StocksInfo(context.Background(), &loms.StocksInfoRequest{Sku: 123})
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.EqualValues(t, 70, resp.Count)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.stockMock.GetStockBySkuIDMock.
			Expect(context.Background(), int64(555)).
			Return(dao.Stock{}, repository.ErrNotFound)

		resp, err := td.server.StocksInfo(context.Background(), &loms.StocksInfoRequest{Sku: 555})
		require.Nil(t, resp)
		assert.Equal(t, codes.NotFound, grpcCode(err))
	})
}

func TestServer_OrderCancel_Awaiting_OK(t *testing.T) {
	t.Parallel()

	t.Run("OK idempotent", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(77)).
			Return(dao.Order{ID: 77, Status: "cancelled"}, nil)

		resp, err := td.server.OrderCancel(context.Background(), &loms.OrderCancelRequest{OrderId: 77})
		require.NoError(t, err)
		require.NotNil(t, resp)
	})

	t.Run("OK awaiting", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		order := dao.Order{
			ID:     10,
			Status: "awaiting payment",
			Items:  []dao.Item{{SkuID: 5, Count: 3}},
		}

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(10)).
			Return(order, nil)

		td.orderMock.SetStatusMock.
			Expect(context.Background(), int64(10), "awaiting payment", "cancelled").
			Return(dao.Order{ID: 10, Status: "cancelled", Items: order.Items}, nil)

		td.stockMock.CancelReserveMock.
			Expect(context.Background(), []dao.Item{{SkuID: 5, Count: 3}}).
			Return(nil)

		resp, err := td.server.OrderCancel(context.Background(), &loms.OrderCancelRequest{OrderId: 10})
		require.NoError(t, err)
		require.NotNil(t, resp)
	})

	t.Run("Invalid status", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(5)).
			Return(dao.Order{ID: 5, Status: "paid"}, nil)

		resp, err := td.server.OrderCancel(context.Background(), &loms.OrderCancelRequest{OrderId: 5})
		require.Nil(t, resp)
		assert.Equal(t, codes.FailedPrecondition, grpcCode(err))
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.orderMock.GetOrderMock.
			Expect(context.Background(), int64(404)).
			Return(dao.Order{}, repository.ErrNotFound)

		resp, err := td.server.OrderCancel(context.Background(), &loms.OrderCancelRequest{OrderId: 404})
		require.Nil(t, resp)
		assert.Equal(t, codes.NotFound, grpcCode(err))
	})
}
