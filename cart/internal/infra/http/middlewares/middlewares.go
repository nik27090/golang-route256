package middlewares

import (
	"net/http"
	tr "route256/cart/internal/infra/tracing"
)

const maxRequestBodyBytes int64 = 1 << 20

func ApplyMiddlewares(route string, h http.Handler, tracer tr.Tracer) http.Handler {
	h = bodyLimit(maxRequestBodyBytes)(h)
	h = logging(h)
	h = tracing(tracer)(h)
	h = httpMetrics()(h)
	h = withRouteLabel(route, h)

	h = recovery(h)
	return h
}
