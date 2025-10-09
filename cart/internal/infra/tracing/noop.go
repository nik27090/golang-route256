package tracing

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace/noop"
)

func NewNoop() *Manager {
	tp := noop.NewTracerProvider()

	otel.SetTracerProvider(tp)
	m := &Manager{
		Provider:   nil,
		Tracer:     tp.Tracer("test"),
		Propagator: nil,
	}

	return m
}
