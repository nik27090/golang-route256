package middlewares

import (
	"net/http"
	"route256/cart/internal/app/server"
	tr "route256/cart/internal/infra/tracing"
)

func tracing(t tr.Tracer) func(handler http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			route, ok := RouteLabelFromCtx(r)
			if !ok {
				route = server.UnknownRoute
			}

			ctx, span := t.Start(r.Context(), route)
			defer span.End()

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
