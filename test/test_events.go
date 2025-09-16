package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Event — структура события
type Event struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

func main() {
	// --- Подключение к RabbitMQ ---
	rabbitURL := "amqp://guest:guest@localhost:5672/"
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	queueName := "analytics_events"
	_, err = ch.QueueDeclare(
		queueName,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,   // args
	)
	if err != nil {
		log.Fatal(err)
	}

	// --- Подключение к ClickHouse ---
	clickhouseConn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{"127.0.0.1:9000"},
		Auth: clickhouse.Auth{
			Database: "analytics",
			Username: "default",
			Password: "",
		},
	})
	if err != nil {
		log.Fatal("ClickHouse connect error:", err)
	}

	ctx := context.Background()

	// --- Создаём таблицу, если нет ---
	err = clickhouseConn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS events (
			id UUID DEFAULT generateUUIDv4(),
			type String,
			payload String,
			created_at DateTime DEFAULT now()
		) ENGINE = MergeTree()
		ORDER BY created_at
	`)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}
	log.Println("Table created successfully!")

	// --- Генерация тестовых событий ---
	for i := 0; i < 5; i++ {
		event := Event{
			Type:    "test_event",
			Payload: fmt.Sprintf("{\"message\":\"hello %d\"}", i+1),
		}

		// Отправка в RabbitMQ
		body, _ := json.Marshal(event)
		err = ch.Publish(
			"",        // exchange
			queueName, // routing key
			false,     // mandatory
			false,     // immediate
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		)
		if err != nil {
			log.Fatal("Failed to publish event:", err)
		}
		log.Println("Event published to RabbitMQ:", string(body))

		// Вставка в ClickHouse
		err = clickhouseConn.Exec(ctx, `
			INSERT INTO events (type, payload, created_at)
			VALUES (?, ?, ?)
		`, event.Type, event.Payload, time.Now())
		if err != nil {
			log.Fatal("Failed to insert into ClickHouse:", err)
		}
		log.Println("Event saved to ClickHouse:", event.Payload)
	}

	log.Println("All test events sent and saved!")
}
