package grpc

import (
	"context"
	"route256/loms/internal/infra/metrics"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func MetricsUnaryInterceptor(m *metrics.GRPCMetrics) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		start := time.Now()
		r, e := handler(ctx, req)
		code := status.Code(e)
		m.IncRequest(info.FullMethod, int(code))
		m.StoreRequestDuration(info.FullMethod, int(code), time.Since(start))
		return r, e
	}
}
