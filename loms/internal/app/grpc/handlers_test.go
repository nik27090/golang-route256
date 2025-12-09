package grpc_test

import (
	grpc_test "route256/loms/internal/app/grpc/minimock"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/domain/repository"
	loms_service "route256/loms/internal/domain/service/loms"
	"route256/loms/pkg/api/loms/v1"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/context"

	"github.com/gojuno/minimock/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"route256/loms/internal/app/grpc"
)

type suite struct {
	t               *testing.T
	mc              *minimock.Controller
	lomsServiceMock *grpc_test.LomsServiceMock
	server          *grpc.Server
}

func newSuite(t *testing.T) *suite {
	t.Helper()
	mc := minimock.NewController(t)

	ls := grpc_test.NewLomsServiceMock(mc)

	s := grpc.NewServer(ls)

	return &suite{
		t:               t,
		mc:              mc,
		lomsServiceMock: ls,
		server:          s,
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

		td.lomsServiceMock.CreateOrderMock.
			Expect(context.Background(), int64(7), []model.Item{{SkuID: 2, Count: 1}, {SkuID: 1, Count: 3}}).
			Return(10, nil)

		resp, err := td.server.OrderCreate(context.Background(), req)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.EqualValues(t, 10, resp.GetOrderId())
	})

	t.Run("Stock not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		req := &loms.OrderCreateRequest{
			UserId: 42,
			Items:  []*loms.Item{{Sku: 100, Count: 1}},
		}

		td.lomsServiceMock.CreateOrderMock.
			Expect(context.Background(), int64(42), []model.Item{{SkuID: 100, Count: 1}}).
			Return(0, repository.ErrNotFound)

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

		td.lomsServiceMock.CreateOrderMock.
			Expect(context.Background(), int64(5), []model.Item{{SkuID: 1, Count: 999}}).
			Return(0, repository.ErrStockLimitIsNotEnough)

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

		td.lomsServiceMock.GetOrderInfoMock.
			Expect(context.Background(), int64(999)).
			Return(model.Order{
				ID:     999,
				UserID: 1,
				Status: model.OrderStatusAwaitingPayment,
				Items:  []model.Item{{SkuID: 1, Count: 1}, {SkuID: 2, Count: 2}, {SkuID: 3, Count: 7}},
			}, nil)

		resp, err := td.server.OrderInfo(context.Background(), &loms.OrderInfoRequest{OrderId: 999})
		require.NoError(t, err)
		require.NotNil(t, resp)

		assert.EqualValues(t, 1, resp.GetUserId())
		assert.Equal(t, model.OrderStatusAwaitingPayment.String(), resp.GetStatus())

		// не имеет смысла после того как перенесли сортировку в репозиторий
		require.Len(t, resp.GetItems(), 3)
		assert.EqualValues(t, 1, resp.GetItems()[0].Sku)
		assert.EqualValues(t, 2, resp.GetItems()[1].Sku)
		assert.EqualValues(t, 3, resp.GetItems()[2].Sku)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.lomsServiceMock.GetOrderInfoMock.
			Expect(context.Background(), int64(123)).
			Return(model.Order{}, repository.ErrNotFound)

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

		orderID := int64(50)

		td.lomsServiceMock.PayOrderMock.
			Expect(context.Background(), orderID).
			Return(nil)

		resp, err := td.server.OrderPay(context.Background(), &loms.OrderPayRequest{OrderId: orderID})
		require.NoError(t, err)
		require.NotNil(t, resp)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.lomsServiceMock.PayOrderMock.
			Expect(context.Background(), int64(1)).
			Return(repository.ErrNotFound)

		resp, err := td.server.OrderPay(context.Background(), &loms.OrderPayRequest{OrderId: 1})
		require.Nil(t, resp)
		assert.Equal(t, codes.NotFound, grpcCode(err))
	})

	t.Run("invalid status", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.lomsServiceMock.PayOrderMock.
			Expect(context.Background(), int64(2)).
			Return(loms_service.ErrOrderIsNotAwaitingPayment)

		resp, err := td.server.OrderPay(context.Background(), &loms.OrderPayRequest{OrderId: 2})
		require.Nil(t, resp)
		assert.Equal(t, codes.FailedPrecondition, grpcCode(err))
	})

	t.Run("already paid", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		orderID := int64(50)

		td.lomsServiceMock.PayOrderMock.
			Expect(context.Background(), orderID).
			Return(nil)

		resp, err := td.server.OrderPay(context.Background(), &loms.OrderPayRequest{OrderId: orderID})
		require.NoError(t, err)
		require.NotNil(t, resp)
	})
}

func TestServer_StocksInfo(t *testing.T) {
	t.Parallel()
	t.Run("OK", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		var (
			sku       = int64(123)
			available = uint32(70)
		)

		td.lomsServiceMock.GetStockInfoMock.
			Expect(context.Background(), sku).
			Return(available, nil)

		resp, err := td.server.StocksInfo(context.Background(), &loms.StocksInfoRequest{Sku: sku})
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.EqualValues(t, available, resp.GetCount())
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		var sku = int64(555)

		td.lomsServiceMock.GetStockInfoMock.
			Expect(context.Background(), sku).
			Return(0, repository.ErrNotFound)

		resp, err := td.server.StocksInfo(context.Background(), &loms.StocksInfoRequest{Sku: sku})
		require.Nil(t, resp)
		assert.Equal(t, codes.NotFound, grpcCode(err))
	})
}

func TestServer_OrderCancel_Awaiting_OK(t *testing.T) {
	t.Parallel()

	t.Run("OK idempotent", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		td.lomsServiceMock.CancelOrderMock.
			Expect(context.Background(), int64(77)).
			Return(nil)

		resp, err := td.server.OrderCancel(context.Background(), &loms.OrderCancelRequest{OrderId: 77})
		require.NoError(t, err)
		require.NotNil(t, resp)
	})

	t.Run("Invalid status", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		var orderID = int64(5)

		td.lomsServiceMock.CancelOrderMock.
			Expect(context.Background(), orderID).
			Return(loms_service.ErrOrderIsNotAwaitingPayment)

		resp, err := td.server.OrderCancel(context.Background(), &loms.OrderCancelRequest{OrderId: orderID})
		require.Nil(t, resp)
		assert.Equal(t, codes.FailedPrecondition, grpcCode(err))
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		td := newSuite(t)

		var orderID = int64(404)

		td.lomsServiceMock.CancelOrderMock.
			Expect(context.Background(), orderID).
			Return(repository.ErrNotFound)

		resp, err := td.server.OrderCancel(context.Background(), &loms.OrderCancelRequest{OrderId: orderID})
		require.Nil(t, resp)
		assert.Equal(t, codes.NotFound, grpcCode(err))
	})
}
