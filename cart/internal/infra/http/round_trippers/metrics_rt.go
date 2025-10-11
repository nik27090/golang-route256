package round_trippers

import (
	"net/http"
	"route256/cart/internal/infra/metrics"
	"strconv"
	"time"
)

type MetricsRoundTripper struct {
	Base http.RoundTripper
}

func (t *MetricsRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()

	route, ok := externalRouteLabelFromCtx(req)
	if !ok {
		route = "unknown"
	}

	resp, err := t.Base.RoundTrip(req)

	status := "error"
	if resp != nil {
		status = strconv.Itoa(resp.StatusCode)
	}

	metrics.IncHttpExternalRequests(route, status)
	metrics.ObserveHttpExternalRequestDuration(route, status, time.Since(start))

	return resp, err
}
