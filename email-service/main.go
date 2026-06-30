package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"goshop/email-service/config"
	"goshop/email-service/kafka"
)

func main() {
	cfg := config.Load()

	consumer := kafka.NewConsumer(cfg)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("Email Service started, listening for events...")
		if err := consumer.Start(); err != nil {
			log.Fatalf("Consumer error: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down email service...")
	consumer.Stop()
}