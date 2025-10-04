package grpc

import (
	"context"
	"errors"
	"log/slog"
	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
	loms_service "route256/loms/internal/domain/service/loms"
	"route256/loms/pkg/api/loms/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:generate minimock -i LomsService -o ./minimock/loms_service_mock.go -n LomsServiceMock -p grpc_test
type LomsService interface {
	CreateOrder(ctx context.Context, userID int64, items []dao.Item) (int64, error)
	GetOrderInfo(ctx context.Context, orderID int64) (dao.Order, error)
	PayOrder(ctx context.Context, orderID int64) error
	CancelOrder(ctx context.Context, orderID int64) error
	GetStockInfo(ctx context.Context, skuID int64) (uint32, error)
}

type Server struct {
	loms.UnimplementedLomsServer

	lomsService LomsService
}

func NewServer(lomsService LomsService) *Server {
	return &Server{
		lomsService: lomsService,
	}
}

func (s *Server) OrderCreate(ctx context.Context, req *loms.OrderCreateRequest) (*loms.OrderCreateResponse, error) {
	daoItems := toDaoItems(req.GetItems())
	orderID, err := s.lomsService.CreateOrder(ctx, req.GetUserId(), daoItems)

	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.FailedPrecondition, "stock not found")
		}
		if errors.Is(err, repository.ErrStockLimitIsNotEnough) {
			return nil, status.Error(codes.FailedPrecondition, "stock limit is not enough")
		}
		slog.Error("order create error", "userID", req.GetUserId(), "items", daoItems, "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &loms.OrderCreateResponse{OrderId: orderID}, nil
}

func (s *Server) OrderInfo(ctx context.Context, req *loms.OrderInfoRequest) (*loms.OrderInfoResponse, error) {
	order, err := s.lomsService.GetOrderInfo(ctx, req.GetOrderId())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "order not found")
		}
		slog.Error("order info error", "orderID", req.OrderId, "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	items := toDtoItems(order.Items)

	return &loms.OrderInfoResponse{
		UserId: order.UserID,
		Status: order.Status.String(),
		Items:  items,
	}, nil
}

func (s *Server) OrderPay(ctx context.Context, req *loms.OrderPayRequest) (*loms.OrderPayResponse, error) {
	if err := s.lomsService.PayOrder(ctx, req.GetOrderId()); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "order not found")
		}
		if errors.Is(err, loms_service.ErrOrderIsNotAwaitingPayment) {
			return nil, status.Error(codes.FailedPrecondition, "order is not awaiting payment")
		}
		slog.Error("order pay error", "orderID", req.OrderId, "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &loms.OrderPayResponse{}, nil
}

func (s *Server) OrderCancel(ctx context.Context, req *loms.OrderCancelRequest) (*loms.OrderCancelResponse, error) {
	err := s.lomsService.CancelOrder(ctx, req.GetOrderId())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "order not found")
		}
		if errors.Is(err, loms_service.ErrOrderIsNotAwaitingPayment) {
			return nil, status.Error(codes.FailedPrecondition, "order is not awaiting payment")
		}
		slog.Error("order cancel error", "orderID", req.OrderId, "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &loms.OrderCancelResponse{}, nil
}

func (s *Server) StocksInfo(ctx context.Context, req *loms.StocksInfoRequest) (*loms.StocksInfoResponse, error) {
	stocksAvailable, err := s.lomsService.GetStockInfo(ctx, req.GetSku())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "stock not found")
		}
		slog.Error("order info error", "skuID", req.GetSku(), "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &loms.StocksInfoResponse{Count: stocksAvailable}, nil
}

func toDaoItems(items []*loms.Item) []dao.Item {
	res := make([]dao.Item, 0, len(items))
	for _, it := range items {
		res = append(res, dao.Item{
			SkuID: it.Sku,
			Count: it.Count,
		})
	}
	return res
}

func toDtoItems(items []dao.Item) []*loms.Item {
	res := make([]*loms.Item, 0, len(items))
	for _, it := range items {
		res = append(res, &loms.Item{
			Sku:   it.SkuID,
			Count: it.Count,
		})
	}
	return res
}
