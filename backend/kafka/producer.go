package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
	"goshop/backend/config"
)

type UserRegisteredEvent struct {
	UserID uint   `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type PasswordResetEvent struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(cfg config.KafkaConfig) *Producer {
	log.Printf("Kafka producer init — brokers: %v, topic: %s", cfg.Brokers, cfg.Topic)
	writer := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Brokers...),
		Topic:    cfg.Topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &Producer{writer: writer}
}

func (p *Producer) PublishUserRegistered(event UserRegisteredEvent) error {
	log.Printf("Kafka: attempting to publish event for %s", event.Email)

	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("Kafka: marshal error: %v", err)
		return err
	}

	err = p.writer.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(event.Email),
		Value: payload,
	})
	if err != nil {
		log.Printf("Kafka: failed to publish: %v", err)
		return err
	}

	log.Printf("Kafka: published user.registered event for %s", event.Email)
	return nil
}

func (p *Producer) PublishPasswordReset(event PasswordResetEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("Kafka: marshal error for password reset: %v", err)
		return err
	}

	writer := &kafka.Writer{
		Addr:     kafka.TCP(p.writer.Addr.String()),
		Topic:    "user.password_reset",
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	err = writer.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(event.Email),
		Value: payload,
	})
	if err != nil {
		log.Printf("Kafka: failed to publish password reset event: %v", err)
		return err
	}

	log.Printf("Kafka: published password.reset event for %s", event.Email)
	return nil
}

func (p *Producer) Close() {
	p.writer.Close()
}