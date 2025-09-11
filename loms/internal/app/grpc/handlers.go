package grpc

import (
	"context"
	"errors"
	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
	"route256/loms/internal/domain/service"
	"route256/loms/pkg/api/loms/v1"
	"sort"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	loms.UnimplementedLomsServer

	orderService service.OrderServiceInterface
	stockService service.StocksServiceInterface
}

func NewServer(orderService service.OrderServiceInterface, stockService service.StocksServiceInterface) *Server {
	return &Server{
		orderService: orderService,
		stockService: stockService,
	}
}

func (s *Server) OrderCreate(ctx context.Context, req *loms.OrderCreateRequest) (*loms.OrderCreateResponse, error) {
	daoItems := toDaoItems(req.Items)
	order, err := s.orderService.CreateOrder(ctx, req.UserId, daoItems)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}

	err = s.stockService.CreateReserve(ctx, daoItems)
	if err != nil {
		order, _ = s.orderService.SetStatus(ctx, order.ID, order.Status, dao.OrderStatusFailed)
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.FailedPrecondition, "stock not found")
		}
		if errors.Is(err, repository.ErrStockLimitIsNotEnough) {
			return nil, status.Error(codes.FailedPrecondition, "stock limit is not enough")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	order, err = s.orderService.SetStatus(ctx, order.ID, order.Status, dao.OrderStatusAwaitingPayment)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &loms.OrderCreateResponse{OrderId: order.ID}, nil
}

func (s *Server) OrderInfo(ctx context.Context, req *loms.OrderInfoRequest) (*loms.OrderInfoResponse, error) {
	order, err := s.orderService.GetOrder(ctx, req.OrderId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "order not found")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	items := toDtoItems(order.Items)
	sort.Slice(items, func(i, j int) bool { return items[i].Sku < items[j].Sku })

	return &loms.OrderInfoResponse{
		UserId: order.UserID,
		Status: order.Status.String(),
		Items:  items,
	}, nil
}

func (s *Server) OrderPay(ctx context.Context, req *loms.OrderPayRequest) (*emptypb.Empty, error) {
	order, err := s.orderService.GetOrder(ctx, req.OrderId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "order not found")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	if order.Status == dao.OrderStatusPaid {
		return &emptypb.Empty{}, nil
	}

	if order.Status != dao.OrderStatusAwaitingPayment {
		return nil, status.Error(codes.FailedPrecondition, "order is not awaiting payment")
	}

	err = s.stockService.ApplyReserve(ctx, order.Items)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}

	order, err = s.orderService.SetStatus(ctx, order.ID, order.Status, dao.OrderStatusPaid)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) OrderCancel(ctx context.Context, req *loms.OrderCancelRequest) (*emptypb.Empty, error) {
	order, err := s.orderService.GetOrder(ctx, req.OrderId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "order not found")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	if order.Status == dao.OrderStatusCancelled {
		return &emptypb.Empty{}, nil
	}

	if order.Status == dao.OrderStatusAwaitingPayment {
		order, err = s.orderService.SetStatus(ctx, order.ID, order.Status, dao.OrderStatusCancelled)
		if err != nil {
			return nil, status.Error(codes.Internal, "internal error")
		}

		err = s.stockService.CancelReserve(ctx, order.Items)
		if err != nil {
			return nil, status.Error(codes.Internal, "internal error")
		}
	} else {
		return nil, status.Error(codes.FailedPrecondition, "order is not awaiting payment")
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) StocksInfo(ctx context.Context, req *loms.StocksInfoRequest) (*loms.StocksInfoResponse, error) {
	stock, err := s.stockService.GetStockBySkuID(ctx, req.Sku)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "stock not found")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &loms.StocksInfoResponse{
		Count: stock.TotalCount - stock.ReservedCount,
	}, nil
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
