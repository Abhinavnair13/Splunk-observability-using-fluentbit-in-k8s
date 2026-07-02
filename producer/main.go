package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type MessagePayload struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Value     string    `json:"value"`
}

func main() {
	// Setup JSON logging to a file for Splunk to read
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("Producer application starting up...")

	// Connect to RabbitMQ
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		logger.Error("RABBITMQ_URL environment variable is not set")
		os.Exit(1)
	}
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		logger.Error("Failed to connect to RabbitMQ", "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		logger.Error("Failed to open a channel", "error", err)
		os.Exit(1)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("jobs", true, false, false, false, nil)
	if err != nil {
		logger.Error("Failed to declare a queue", "error", err)
		os.Exit(1)
	}

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	count := 1
	for range ticker.C {
		payload := MessagePayload{
			ID:        fmt.Sprintf("msg-%d", count),
			Timestamp: time.Now(),
			Value:     fmt.Sprintf("Metric data point %d", count),
		}

		body, _ := json.Marshal(payload)

		err = ch.PublishWithContext(context.Background(), "", q.Name, false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})

		if err != nil {
			logger.Error("Failed to publish message", "message_id", payload.ID, "error", err)
		} else {
			logger.Info("Successfully published message to RabbitMQ",
				"message_id", payload.ID,
				"queue", q.Name,
				"status", "success",
			)
		}
		count++
	}
}
