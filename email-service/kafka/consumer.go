package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
	"goshop/email-service/config"
	"goshop/email-service/email"
)

type UserRegisteredEvent struct {
	UserID uint   `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type Consumer struct {
	reader      *kafka.Reader
	emailSender *email.Sender
	ctx         context.Context
	cancel      context.CancelFunc
}

func NewConsumer(cfg config.Config) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Kafka.Brokers,
		Topic:    cfg.Kafka.Topic,
		GroupID:  cfg.Kafka.GroupID,
		MinBytes: 1,
		MaxBytes: 10e6, // 10MB
	})

	ctx, cancel := context.WithCancel(context.Background())

	return &Consumer{
		reader:      reader,
		emailSender: email.NewSender(cfg.Email),
		ctx:         ctx,
		cancel:      cancel,
	}
}

func (c *Consumer) Start() error {
	for {
		msg, err := c.reader.ReadMessage(c.ctx)
		if err != nil {
			// Context bị cancel (shutdown) thì thoát bình thường
			if c.ctx.Err() != nil {
				return nil
			}
			log.Printf("Kafka: error reading message: %v", err)
			continue
		}

		var event UserRegisteredEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("Kafka: failed to unmarshal event: %v", err)
			continue
		}

		log.Printf("Kafka: received user.registered event for %s", event.Email)

		if err := c.emailSender.SendWelcomeEmail(event.Email, event.Name); err != nil {
			log.Printf("Email: failed to send welcome email to %s: %v", event.Email, err)
		} else {
			log.Printf("Email: welcome email sent to %s", event.Email)
		}
	}
}

func (c *Consumer) Stop() {
	c.cancel()
	c.reader.Close()
}	