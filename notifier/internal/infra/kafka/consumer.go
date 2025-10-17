package kafka

import (
	"context"
	"encoding/json"
	"route256/notifier/internal/infra/logger"
	"time"

	"github.com/IBM/sarama"
)

type OrderEvent struct {
	OrderID int64     `json:"order_id"`
	Status  string    `json:"status"`
	Moment  time.Time `json:"moment"`
}

type Handler func(ctx context.Context, ev OrderEvent) error

type Consumer struct {
	group  sarama.ConsumerGroup
	topic  string
	handle Handler
}

func NewConsumer(brokers []string, groupID, topic string, h Handler) (*Consumer, error) {
	cfg := sarama.NewConfig()
	cfg.ClientID = "notifier-consumer"
	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	cfg.Consumer.Offsets.AutoCommit.Enable = true
	cfg.Consumer.Offsets.AutoCommit.Interval = 1 * time.Second

	group, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
	if err != nil {
		logger.Fatalw("kafka consumer group create error", "err", err)
		return nil, err
	}
	return &Consumer{group: group, topic: topic, handle: h}, nil
}

func (c *Consumer) Run(ctx context.Context) error {
	handler := &groupHandler{h: c.handle}
	for {
		if err := c.group.Consume(ctx, []string{c.topic}, handler); err != nil {
			logger.Errorw("kafka consume error", "err", err)
			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

func (c *Consumer) Close() error { return c.group.Close() }

type groupHandler struct {
	h Handler
}

func (g *groupHandler) Setup(_ sarama.ConsumerGroupSession) error {
	logger.Infow("consumer setup")
	return nil
}

func (g *groupHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	logger.Infow("consumer cleanup")
	return nil
}

func (g *groupHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var ev OrderEvent
		if err := json.Unmarshal(msg.Value, &ev); err != nil {
			logger.Errorw("bad message json", "err", err, "value", string(msg.Value))
			sess.MarkMessage(msg, "bad json")
			continue
		}

		if err := g.h(sess.Context(), ev); err != nil {
			logger.Warnw("handle failed", "order_id", ev.OrderID, "status", ev.Status, "err", err)
			continue
		}

		sess.MarkMessage(msg, "")
	}
	return nil
}
