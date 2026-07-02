package main

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"os"
	"time"

	_ "github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
)

type MessagePayload struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Value     string    `json:"value"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("Consumer application starting up...")

	// Connect to PostgreSQL
	pgURL := os.Getenv("POSTGRES_URL")
	if pgURL == "" {
		logger.Error("POSTGRES_URL environment variable is not set")
		os.Exit(1)
	}
	db, err := sql.Open("postgres", pgURL)
	if err != nil {
		logger.Error("Database connection configuration failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Create table if it doesn't exist
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS messages (id TEXT PRIMARY KEY, msg_timestamp TIMESTAMP, value TEXT, processed_at TIMESTAMP)`)
	if err != nil {
		logger.Error("Failed to create schema", "error", err)
		os.Exit(1)
	}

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
		logger.Error("Failed to declare queue", "error", err)
		os.Exit(1)
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		logger.Error("Failed to register consumer", "error", err)
		os.Exit(1)
	}

	logger.Info("Consumer successfully connected and waiting for messages...")

	for d := range msgs {
		startTime := time.Now()
		var payload MessagePayload
		if err := json.Unmarshal(d.Body, &payload); err != nil {
			logger.Error("Failed to parse JSON payload", "error", err)
			continue
		}

		// Insert into DB
		_, err = db.Exec("INSERT INTO messages (id, msg_timestamp, value, processed_at) VALUES ($1, $2, $3, $4)",
			payload.ID, payload.Timestamp, payload.Value, time.Now())

		duration := time.Since(startTime)

		if err != nil {
			logger.Error("Failed to persist message to Postgres",
				"message_id", payload.ID,
				"error", err,
				"duration_ms", duration.Milliseconds(),
			)
		} else {
			logger.Info("Successfully processed and stored message",
				"message_id", payload.ID,
				"status", "success",
				"duration_ms", duration.Milliseconds(),
			)
		}
	}
}
