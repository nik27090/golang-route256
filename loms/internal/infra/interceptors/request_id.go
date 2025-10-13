package interceptors

import (
	"route256/loms/internal/infra/logger"

	"github.com/google/uuid"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func RequestIDUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if vals := md.Get(logger.RequestIDHeader); len(vals) > 0 && vals[0] != "" {
				ctx = logger.WithRequestID(ctx, vals[0])
			}
		}

		if v := ctx.Value(logger.CtxKeyRequestID); v == nil || v == "" {
			ctx = logger.WithRequestID(ctx, uuid.NewString())
		}

		return handler(ctx, req)
	}
}
