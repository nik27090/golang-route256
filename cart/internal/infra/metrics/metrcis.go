package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	grpcExternalRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{Namespace: "app_external", Subsystem: "grpc", Name: "requests_total", Help: "Outgoing gRPC requests"},
		[]string{"method", "code"},
	)
	grpcExternalRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{Namespace: "app_external", Subsystem: "grpc", Name: "request_duration_seconds", Help: "Outgoing gRPC request duration"},
		[]string{"method", "code"},
	)
	httpExternalRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{Namespace: "app_external", Subsystem: "http", Name: "requests_total", Help: "Incoming HTTP requests"},
		[]string{"route", "status"},
	)
	httpExternalRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{Namespace: "app_external", Subsystem: "http", Name: "request_duration_seconds", Help: "Incoming HTTP request duration"},
		[]string{"route", "status"},
	)
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{Namespace: "app", Subsystem: "http", Name: "requests_total", Help: "Incoming HTTP requests"},
		[]string{"route", "status"},
	)
	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{Namespace: "app", Subsystem: "http", Name: "request_duration_seconds", Help: "Incoming HTTP request duration"},
		[]string{"route", "status"},
	)
)

func IncGrpcExternalRequests(method string, code int) {
	grpcExternalRequestsTotal.WithLabelValues(method, strconv.Itoa(code)).Inc()
}

func ObserveGrpcExternalRequestDuration(method string, code int, duration time.Duration) {
	grpcExternalRequestDuration.WithLabelValues(method, strconv.Itoa(code)).Observe(duration.Seconds())
}

func IncHTTPExternalRequests(route string, status string) {
	httpExternalRequestsTotal.WithLabelValues(route, status).Inc()
}

func ObserveHTTPExternalRequestDuration(route string, status string, duration time.Duration) {
	httpExternalRequestDuration.WithLabelValues(route, status).Observe(duration.Seconds())
}

func IncHTTPRequests(route string, status string) {
	httpRequestsTotal.WithLabelValues(route, status).Inc()
}

func ObserveHTTPRequestDuration(route string, status string, duration time.Duration) {
	httpRequestDuration.WithLabelValues(route, status).Observe(duration.Seconds())
}
