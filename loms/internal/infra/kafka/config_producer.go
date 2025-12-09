package kafka

import (
	"github.com/IBM/sarama"
	"time"
)

type ProducerConfig struct {
	Brokers []string
	Client  string
	Retries int
}

func newSaramaConfig(cfg ProducerConfig) *sarama.Config {
	c := sarama.NewConfig()
	c.ClientID = cfg.Client
	c.Producer.Retry.Max = cfg.Retries
	c.Producer.Retry.Backoff = 100 * time.Millisecond
	c.Net.MaxOpenRequests = 1
	c.Producer.Return.Successes = true
	c.Producer.Return.Errors = true
	c.Producer.Idempotent = false
	c.Producer.RequiredAcks = sarama.WaitForAll
	c.Producer.Partitioner = sarama.NewHashPartitioner
	return c
}
