package interceptors

import (
	"context"
	"route256/loms/internal/infra/metrics"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func MetricsUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		start := time.Now()
		r, e := handler(ctx, req)
		code := status.Code(e)
		metrics.IncGrpcRequest(info.FullMethod, int(code))
		metrics.StoreGrpcRequestDuration(info.FullMethod, int(code), time.Since(start))
		return r, e
	}
}
