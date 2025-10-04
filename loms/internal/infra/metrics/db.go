package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	DBStatusOk    = "Ok"
	DBStatusError = "Error"
	Select        = "SELECT"
	Insert        = "INSERT"
	Update        = "UPDATE"
)

type DBMetrics struct {
	reqs *prometheus.CounterVec
	dur  *prometheus.HistogramVec
}

func NewDBMetrics(ns string) *DBMetrics {
	m := &DBMetrics{
		reqs: promauto.NewCounterVec(
			prometheus.CounterOpts{Namespace: ns, Subsystem: "db", Name: "queries_total", Help: "DB queries"},
			[]string{"op"},
		),
		dur: promauto.NewHistogramVec(
			prometheus.HistogramOpts{Namespace: ns, Subsystem: "db", Name: "query_duration_seconds", Help: "DB query duration"},
			[]string{"op", "status"},
		),
	}
	return m
}

func (m *DBMetrics) Inc(op string) {
	m.reqs.WithLabelValues(op).Inc()
}
func (m *DBMetrics) Observe(op, status string, d time.Duration) {
	m.dur.WithLabelValues(op, status).Observe(d.Seconds())
}
