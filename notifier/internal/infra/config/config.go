package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Service struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		LogLevel string `yaml:"log_level"`
	} `yaml:"service"`
	Kafka struct {
		Host            string `yaml:"host"`
		Port            int    `yaml:"port"`
		Brokers         string `yaml:"brokers"`
		Topic           string `yaml:"order_topic"`
		ConsumerGroupID string `yaml:"consumer_group_id"`
	}
}

func LoadConfig(filename string) (*Config, error) {
	f, err := os.Open(filename) // #nosec G304
	if err != nil {
		return nil, err
	}
	defer f.Close()

	config := &Config{}
	if err := yaml.NewDecoder(f).Decode(config); err != nil {
		return nil, err
	}

	return config, nil
}
