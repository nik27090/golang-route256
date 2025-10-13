package middlewares

import (
	"net/http"
	"route256/cart/internal/app/server"
	"route256/cart/internal/infra/logger"
	"runtime/debug"
	"time"
)

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		startTime := time.Now()
		route, ok := RouteLabelFromCtx(r)
		if !ok {
			route = server.UnknownRoute
		}

		logger.InfowCtx(r.Context(), "Incoming Request",
			"route", route,
			"remote_addr", r.RemoteAddr,
		)

		next.ServeHTTP(sw, r)

		logger.InfowCtx(r.Context(), "Response",
			"route", route,
			"status", sw.status,
			"duration_ms", time.Since(startTime).Milliseconds(),
		)
	})
}

func recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.ErrorwCtx(r.Context(),
					"panic recovered",
					"panic", rec,
					"stack", string(debug.Stack()),
				)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
