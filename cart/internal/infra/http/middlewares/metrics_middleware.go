package middlewares

import (
	"net/http"
	"route256/cart/internal/app/server"
	"route256/cart/internal/infra/metrics"
	"strconv"
	"time"
)

func httpMetrics() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rw, r)

			route, ok := RouteLabelFromCtx(r)
			if !ok {
				route = server.UnknownRoute
			}
			metrics.IncHTTPRequests(route, strconv.Itoa(rw.status))
			metrics.ObserveHTTPRequestDuration(route, strconv.Itoa(rw.status), time.Since(start))
		})
	}
}
