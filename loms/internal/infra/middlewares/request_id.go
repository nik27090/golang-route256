package middlewares

import (
	"net/http"
	"route256/loms/internal/infra/logger"

	"github.com/google/uuid"
	"golang.org/x/net/context"
)

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(logger.RequestIDHeader)
		if id == "" {
			id = uuid.NewString()
			w.Header().Set(logger.RequestIDHeader, id)
			r.Header.Set(logger.RequestIDHeader, id)
		}
		ctx := context.WithValue(r.Context(), logger.CtxKeyRequestID, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
