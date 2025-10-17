package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"route256/loms/internal/infra/logger"
	"strconv"
	"time"

	"github.com/IBM/sarama"
)

type OrderEvent struct {
	OrderID int64     `json:"order_id"`
	Status  string    `json:"status"`
	Moment  time.Time `json:"moment"`
}

type Producer struct {
	topic string
	sp    sarama.SyncProducer
}

func NewProducer(brokers []string, topic string) (*Producer, error) {
	cfg := sarama.NewConfig()
	cfg.ClientID = "loms-producer"
	cfg.Producer.Retry.Max = 100
	cfg.Producer.Retry.Backoff = 100 * time.Millisecond
	cfg.Net.MaxOpenRequests = 1
	cfg.Producer.Return.Successes = true
	cfg.Producer.Return.Errors = true
	cfg.Producer.Idempotent = false
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Partitioner = sarama.NewHashPartitioner

	sp, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		logger.Fatalw("kafka sync producer", "brokers", brokers, "clientID", "topic", topic, "err", err)
		return nil, fmt.Errorf("kafka sync producer: %w", err)
	}
	return &Producer{topic: topic, sp: sp}, nil
}

func (p *Producer) Publish(ctx context.Context, ev OrderEvent) {
	logger.InfowCtx(ctx, "publish event", "orderID", ev.OrderID, "status", ev.Status, "moment", ev.Moment)
	payload, err := json.Marshal(ev)
	if err != nil {
		logger.ErrorwCtx(ctx, "marshal event", "err", err)
		return
	}
	msg := &sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(strconv.FormatInt(ev.OrderID, 10)),
		Value: sarama.ByteEncoder(payload),
	}

	_, _, err = p.sp.SendMessage(msg)
	if err != nil {
		logger.WarnwCtx(ctx, "kafka publish failed", "order_id", ev.OrderID, "status", ev.Status, "err", err)
	}
}

func (p *Producer) PublishSlice(ctx context.Context, events []OrderEvent) {
	logger.InfowCtx(ctx, "publish events", "count", len(events))
	for _, ev := range events {
		p.Publish(ctx, ev)
	}
}

func (p *Producer) Close() error {
	logger.Infow("close kafka producer")
	return p.sp.Close()
}
