package config

import (
	"os"
	"strings"
)

type KafkaConfig struct {
	Brokers []string
	Topic   string
}

func LoadKafkaConfig() KafkaConfig {
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		if os.Getenv("DOCKERIZED") == "true" {
			brokers = "kafka:9092"
		} else {
			brokers = "localhost:9092"
		}
	}

	return KafkaConfig{
		Brokers: strings.Split(brokers, ","),
		Topic:   "user.registered",
	}
}