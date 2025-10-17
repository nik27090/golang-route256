package loms_service_test

import (
	"context"
	"route256/loms/internal/infra/kafka"
)

type nopPublisher struct{}

func (nopPublisher) Publish(_ context.Context, _ kafka.OrderEvent)        {}
func (nopPublisher) PublishSlice(_ context.Context, _ []kafka.OrderEvent) {}
func (nopPublisher) Close() error                                         { return nil }
