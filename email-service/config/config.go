package config

import "os"

type Config struct {
	Kafka KafkaConfig
	Email EmailConfig
}

type KafkaConfig struct {
	Brokers []string
	Topic   string
	GroupID string
}

type EmailConfig struct {
	SMTPHost string
	SMTPPort string
	Username string // Gmail address
	Password string // Gmail App Password
	From     string
}

func Load() Config {
	return Config{
		Kafka: KafkaConfig{
			Brokers: []string{os.Getenv("KAFKA_BROKERS")},
			Topic:   "user.registered",
			GroupID: "email-service-group",
		},
		Email: EmailConfig{
			SMTPHost: "smtp.gmail.com",
			SMTPPort: "587",
			Username: os.Getenv("GMAIL_USER"),
			Password: os.Getenv("GMAIL_APP_PASSWORD"),
			From:     os.Getenv("GMAIL_USER"),
		},
	}
}