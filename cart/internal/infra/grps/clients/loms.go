package grpc_clients

import (
	"fmt"
	"route256/cart/internal/infra/logger"
	"route256/cart/pkg/loms/v1"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
)

type LomsClient struct {
	conn *grpc.ClientConn
	lc   loms.LomsClient
}

func NewLomsClient(addr string, opts []grpc.DialOption) (*LomsClient, error) {
	conn, err := grpc.NewClient("dns:///"+addr, opts...)
	if err != nil {
		logger.Errorw("dial loms", "error", err)
		return nil, fmt.Errorf("dial loms: %w", err)
	}
	return &LomsClient{conn: conn, lc: loms.NewLomsClient(conn)}, nil
}

func (c *LomsClient) OrderCreate(ctx context.Context, userID int64, items []loms.Item) (int64, error) {
	req := &loms.OrderCreateRequest{
		UserId: userID,
		Items:  toPtrSlice(items),
	}
	resp, err := c.lc.OrderCreate(ctx, req)
	if err != nil {
		logger.ErrorwCtx(ctx, "Request: create order", "error", err)
		return 0, err
	}
	return resp.GetOrderId(), nil
}

func (c *LomsClient) StocksInfo(ctx context.Context, sku int64) (uint32, error) {
	resp, err := c.lc.StocksInfo(ctx, &loms.StocksInfoRequest{Sku: sku})
	if err != nil {
		logger.ErrorwCtx(ctx, "Request: stocks info", "error", err)
		return 0, err
	}
	return resp.GetCount(), nil
}

func toPtrSlice(items []loms.Item) []*loms.Item {
	itemsPtr := make([]*loms.Item, len(items))
	for i := range items {
		itemsPtr[i] = &items[i]
	}
	return itemsPtr
}
