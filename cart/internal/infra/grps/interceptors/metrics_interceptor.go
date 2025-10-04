package interceptors

import (
	"route256/cart/internal/infra/metrics"
	"time"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func MetricsUnaryInterceptor(m *metrics.GRPCMetrics) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req interface{},
		reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		start := time.Now()

		err := invoker(ctx, method, req, reply, cc, opts...)
		st := status.Convert(err)
		code := int(st.Code())

		m.IncRequest(method, code)
		m.StoreRequestDuration(method, code, time.Since(start))

		return err
	}
}
