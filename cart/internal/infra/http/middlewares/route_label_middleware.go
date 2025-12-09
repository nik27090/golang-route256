package middlewares

import (
	"net/http"

	"golang.org/x/net/context"
)

type routeKey struct{}

func withRouteLabel(pattern string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), routeKey{}, pattern)
		h.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RouteLabelFromCtx(r *http.Request) (string, bool) {
	if v, ok := r.Context().Value(routeKey{}).(string); ok && v != "" {
		return v, true
	}
	return "", false
}
