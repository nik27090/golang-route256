package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/prometheus/client_golang/prometheus"
)

type HTTPMetrics struct {
	requestsTotal   *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
}

func NewHTTPMetrics(ns string) *HTTPMetrics {
	m := &HTTPMetrics{
		requestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{Namespace: ns, Subsystem: "http", Name: "requests_total", Help: "Incoming HTTP requests"},
			[]string{"route", "status"},
		),
		requestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{Namespace: ns, Subsystem: "http", Name: "request_duration_seconds", Help: "Incoming HTTP request duration"},
			[]string{"route", "status"},
		),
	}
	return m
}

func (m *HTTPMetrics) IncRequest(route string, status string) {
	m.requestsTotal.WithLabelValues(route, status).Inc()
}

func (m *HTTPMetrics) StoreRequestDuration(route string, status string, duration time.Duration) {
	m.requestDuration.WithLabelValues(route, status).Observe(duration.Seconds())
}
