package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const (
	DBStatusOk    = "Ok"
	DBStatusError = "Error"
	Select        = "SELECT"
	Insert        = "INSERT"
	Update        = "UPDATE"
)

var (
	postgresRequestCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{Namespace: "postgres", Subsystem: "db", Name: "queries_total", Help: "DB queries"},
		[]string{"op"},
	)
	postgresRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{Namespace: "postgres", Subsystem: "db", Name: "query_duration_seconds", Help: "DB query duration"},
		[]string{"op", "status"},
	)
	grpcRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{Namespace: "app", Subsystem: "grpc", Name: "requests_total", Help: "Incoming gRPC requests"},
		[]string{"method", "code"},
	)
	grpcRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{Namespace: "app", Subsystem: "grpc", Name: "request_duration_seconds", Help: "Incoming gRPC request duration"},
		[]string{"method", "code"},
	)
)

func PostgresRequestIncrement(op string) {
	postgresRequestCounter.WithLabelValues(op).Inc()
}

func PostgresRequestDuration(op, status string, d time.Duration) {
	postgresRequestDuration.WithLabelValues(op, status).Observe(d.Seconds())
}

func IncGrpcRequest(method string, code int) {
	grpcRequestsTotal.WithLabelValues(method, strconv.Itoa(code)).Inc()
}

func StoreGrpcRequestDuration(method string, code int, duration time.Duration) {
	grpcRequestDuration.WithLabelValues(method, strconv.Itoa(code)).Observe(duration.Seconds())
}
