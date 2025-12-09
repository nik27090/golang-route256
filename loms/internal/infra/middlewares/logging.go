package middlewares

import (
	"net/http"
	"route256/loms/internal/infra/logger"
	"strings"
	"time"
)

func HTTPLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasPrefix(path, "/metrics") || strings.HasPrefix(path, "/swagger") {
			next.ServeHTTP(w, r)
			return
		}
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()

		logger.InfowCtx(r.Context(), "http request",
			"method", r.Method,
			"path", path,
			"remote", r.RemoteAddr,
		)

		next.ServeHTTP(sw, r)

		logger.InfowCtx(r.Context(), "http response",
			"method", r.Method,
			"path", path,
			"status", sw.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
