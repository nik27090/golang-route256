package order_event_service

import (
	"encoding/json"
	"github.com/IBM/sarama"
	"golang.org/x/net/context"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/infra/logger"
	"strconv"
)

type EventProducer interface {
	Publish(_ context.Context, topic string, key sarama.Encoder, value sarama.Encoder) error
}

type OrderEventService struct {
	topic    string
	producer EventProducer
}

func NewOrderEventService(topic string, producer EventProducer) *OrderEventService {
	return &OrderEventService{producer: producer, topic: topic}
}

func (o *OrderEventService) Publish(ctx context.Context, ev *model.OrderStatusEvent) {
	if ev == nil {
		return
	}
	logger.InfowCtx(ctx, "publish event", "orderID", ev.OrderID, "status", ev.Status, "moment", ev.Moment)
	payload, err := json.Marshal(ev)
	if err != nil {
		logger.ErrorwCtx(ctx, "marshal event", "err", err)
		return
	}
	msgKey := sarama.StringEncoder(strconv.FormatInt(ev.OrderID, 10))
	msgValue := sarama.ByteEncoder(payload)

	err = o.producer.Publish(ctx, o.topic, msgKey, msgValue)
	if err != nil {
		logger.WarnwCtx(ctx, "kafka publish failed", "order_id", ev.OrderID, "status", ev.Status, "err", err)
		return
	}
}

func (o *OrderEventService) PublishSlice(ctx context.Context, events []model.OrderStatusEvent) {
	logger.InfowCtx(ctx, "publish events", "count", len(events))
	for _, ev := range events {
		o.Publish(ctx, &ev)
	}
}
