package round_trippers

import (
	"context"
	"net/http"
)

type extRouteKey struct{}

func WithExternalRouteLabel(req *http.Request, label string) *http.Request {
	ctx := context.WithValue(req.Context(), extRouteKey{}, label)
	return req.WithContext(ctx)
}

func externalRouteLabelFromCtx(req *http.Request) (string, bool) {
	v, ok := req.Context().Value(extRouteKey{}).(string)
	return v, ok && v != ""
}
