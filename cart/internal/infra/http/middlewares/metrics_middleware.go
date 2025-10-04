package middlewares

import (
	"net/http"
	"route256/cart/internal/infra/metrics"
	"strconv"
	"time"
)

func HTTPMetrics(m *metrics.HTTPMetrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rw, r)

			route, ok := RouteLabelFromCtx(r)
			if !ok {
				route = "unknown"
			}
			m.IncRequest(route, strconv.Itoa(rw.status))
			m.StoreRequestDuration(route, strconv.Itoa(rw.status), time.Since(start))
		})
	}
}
