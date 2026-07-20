package config

import (
	"os"
	"strings"
)

type Config struct {
	Kafka KafkaConfig
	Email EmailConfig
}

type KafkaConfig struct {
	Brokers []string
	Topics  []string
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
	gmailUser := strings.TrimSpace(os.Getenv("GMAIL_USER"))
	gmailPass := strings.ReplaceAll(os.Getenv("GMAIL_APP_PASSWORD"), " ", "")

	return Config{
		Kafka: KafkaConfig{
			Brokers: []string{os.Getenv("KAFKA_BROKERS")},
			Topics:  []string{"user.registered", "user.password_reset"},
			GroupID: "email-service-group",
		},
		Email: EmailConfig{
			SMTPHost: "smtp.gmail.com",
			SMTPPort: "587",
			Username: gmailUser,
			Password: gmailPass,
			From:     gmailUser,
		},
	}
}