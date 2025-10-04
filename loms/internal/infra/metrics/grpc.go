package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type GRPCMetrics struct {
	requestsTotal   *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
}

func NewGRPCMetrics(ns string) *GRPCMetrics {
	m := &GRPCMetrics{
		requestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{Namespace: ns, Subsystem: "grpc", Name: "requests_total", Help: "Incoming gRPC requests"},
			[]string{"method", "code"},
		),
		requestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{Namespace: ns, Subsystem: "grpc", Name: "request_duration_seconds", Help: "Incoming gRPC request duration"},
			[]string{"method", "code"},
		),
	}
	return m
}

func (m *GRPCMetrics) IncRequest(method string, code int) {
	m.requestsTotal.WithLabelValues(method, strconv.Itoa(code)).Inc()
}

func (m *GRPCMetrics) StoreRequestDuration(method string, code int, duration time.Duration) {
	m.requestDuration.WithLabelValues(method, strconv.Itoa(code)).Observe(duration.Seconds())
}
