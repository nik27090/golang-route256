package loms_service_test

import (
	"context"
	"route256/loms/internal/domain/model"
)

type nopPublisher struct{}

func (nopPublisher) Publish(_ context.Context, _ model.OrderStatusEvent)        {}
func (nopPublisher) PublishSlice(_ context.Context, _ []model.OrderStatusEvent) {}
func (nopPublisher) Close() error                                               { return nil }
