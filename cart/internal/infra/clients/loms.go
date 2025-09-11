package clients

import (
	"fmt"
	"route256/cart/internal/domain/cart/service"
	"route256/cart/pkg/loms/v1"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type lomsClient struct {
	conn *grpc.ClientConn
	lc   loms.LomsClient
}

func NewLomsClient(addr string) (service.LomsClientInterface, error) {
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	conn, err := grpc.NewClient("dns:///"+addr, opts...)
	if err != nil {
		return nil, fmt.Errorf("dial loms: %w", err)
	}
	return &lomsClient{conn: conn, lc: loms.NewLomsClient(conn)}, nil
}

func (c *lomsClient) OrderCreate(ctx context.Context, userID int64, items []loms.Item) (int64, error) {
	req := &loms.OrderCreateRequest{
		UserId: userID,
		Items:  toPtrSlice(items),
	}
	resp, err := c.lc.OrderCreate(ctx, req)
	if err != nil {
		return 0, err
	}
	return resp.OrderId, nil
}

func (c *lomsClient) StocksInfo(ctx context.Context, sku int64) (uint32, error) {
	resp, err := c.lc.StocksInfo(ctx, &loms.StocksInfoRequest{Sku: sku})
	if err != nil {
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
