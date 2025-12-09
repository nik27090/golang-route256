package kafka

import (
	"context"
	"fmt"
	"github.com/IBM/sarama"
	"route256/loms/internal/infra/logger"
)

type Producer struct {
	sp sarama.SyncProducer
}

func NewProducer(cfg ProducerConfig) (*Producer, error) {
	saramaConfig := newSaramaConfig(cfg)

	sp, err := sarama.NewSyncProducer(cfg.Brokers, saramaConfig)
	if err != nil {
		logger.Fatalw("kafka sync producer", "brokers", cfg.Brokers, "clientID", "err", err)
		return nil, fmt.Errorf("kafka sync producer: %w", err)
	}
	return &Producer{sp: sp}, nil
}

func (p *Producer) Publish(_ context.Context, topic string, key sarama.Encoder, value sarama.Encoder) error {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   key,
		Value: value,
	}
	_, _, err := p.sp.SendMessage(msg)
	if err != nil {
		return err
	}
	return nil
}

func (p *Producer) Close() error {
	logger.Infow("close kafka producer")
	return p.sp.Close()
}
