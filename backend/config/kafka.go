package config

import "os"

type KafkaConfig struct {
	Brokers []string
	Topic   string
}

func LoadKafkaConfig() KafkaConfig {
	return KafkaConfig{
		Brokers: []string{os.Getenv("KAFKA_BROKERS")},
		Topic:   "user.registered",
	}
}