package interceptors

import (
	"route256/loms/internal/infra/logger"
	"time"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func LoggingUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		start := time.Now()

		logger.InfowCtx(ctx, "grpc request",
			"method", info.FullMethod,
		)

		resp, err = handler(ctx, req)

		code := status.Code(err).String()
		durMs := time.Since(start).Milliseconds()

		logger.InfowCtx(ctx, "grpc response",
			"method", info.FullMethod,
			"code", code,
			"duration_ms", durMs,
		)
		return resp, err
	}
}
