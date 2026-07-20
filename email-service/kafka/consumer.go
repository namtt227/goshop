package kafka

import (
	"context"
	"encoding/json"
	"fmt"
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

type PasswordResetEvent struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

type Consumer struct {
	readers     []*kafka.Reader
	emailSender *email.Sender
	ctx         context.Context
	cancel      context.CancelFunc
}

func NewConsumer(cfg config.Config) *Consumer {
	log.Printf("Initializing Kafka Consumer with brokers: %v, topics: %v, group ID: %s", cfg.Kafka.Brokers, cfg.Kafka.Topics, cfg.Kafka.GroupID)
	readers := make([]*kafka.Reader, len(cfg.Kafka.Topics))
	for i, topic := range cfg.Kafka.Topics {
		readers[i] = kafka.NewReader(kafka.ReaderConfig{
			Brokers:  cfg.Kafka.Brokers,
			Topic:    topic,
			GroupID:  cfg.Kafka.GroupID,
			MinBytes: 1,
			MaxBytes: 10e6, // 10MB
		})
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Consumer{
		readers:     readers,
		emailSender: email.NewSender(cfg.Email),
		ctx:         ctx,
		cancel:      cancel,
	}
}

func classifyEventType(payload []byte) (string, error) {
	var generic map[string]any
	if err := json.Unmarshal(payload, &generic); err != nil {
		return "", err
	}

	if _, ok := generic["user_id"]; ok {
		return "user_registered", nil
	}
	if _, ok := generic["otp"]; ok {
		return "password_reset", nil
	}

	return "", fmt.Errorf("unknown event type")
}

func (c *Consumer) Start() error {
	for _, r := range c.readers {
		go func(reader *kafka.Reader) {
			topic := reader.Config().Topic
			log.Printf("Starting consumer goroutine for topic: %s", topic)
			for {
				log.Printf("Reader (%s) waiting for message...", topic)
				msg, err := reader.ReadMessage(c.ctx)
				if err != nil {
					if c.ctx.Err() != nil {
						log.Printf("Reader (%s) context cancelled, exiting goroutine", topic)
						return
					}
					log.Printf("Kafka (topic %s): error reading message: %v", topic, err)
					continue
				}

				log.Printf("Reader (%s) received message of size %d bytes", topic, len(msg.Value))
				eventType, err := classifyEventType(msg.Value)
				if err != nil {
					log.Printf("Kafka (topic %s): failed to classify event: %v", topic, err)
					continue
				}

				log.Printf("Kafka (topic %s): classified event type: %s", topic, eventType)
				switch eventType {
				case "user_registered":
					var userEvent UserRegisteredEvent
					if err := json.Unmarshal(msg.Value, &userEvent); err != nil {
						log.Printf("Kafka: failed to unmarshal user event: %v", err)
						continue
					}
					log.Printf("Kafka: received user.registered event for %s", userEvent.Email)
					if err := c.emailSender.SendWelcomeEmail(userEvent.Email, userEvent.Name); err != nil {
						log.Printf("Email: failed to send welcome email to %s: %v", userEvent.Email, err)
					} else {
						log.Printf("Email: welcome email sent to %s", userEvent.Email)
					}
				case "password_reset":
					var resetEvent PasswordResetEvent
					if err := json.Unmarshal(msg.Value, &resetEvent); err != nil {
						log.Printf("Kafka: failed to unmarshal password reset event: %v", err)
						continue
					}
					log.Printf("Kafka: received password.reset event for %s", resetEvent.Email)
					if err := c.emailSender.SendPasswordResetEmail(resetEvent.Email, resetEvent.OTP); err != nil {
						log.Printf("Email: failed to send password reset email to %s: %v", resetEvent.Email, err)
					} else {
						log.Printf("Email: password reset email sent to %s", resetEvent.Email)
					}
				default:
					log.Printf("Kafka: unsupported event type: %s", eventType)
				}
			}
		}(r)
	}

	<-c.ctx.Done()
	return nil
}

func (c *Consumer) Stop() {
	c.cancel()
	for _, r := range c.readers {
		r.Close()
	}
}	