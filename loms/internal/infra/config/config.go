package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Service struct {
		Host     string `yaml:"host"`
		GrpcPort int    `yaml:"grpc_port"`
		HTTPPort int    `yaml:"http_port"`
	} `yaml:"service"`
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
