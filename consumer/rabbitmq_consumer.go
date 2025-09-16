package consumer

import (
	_ "context"
	"encoding/json"
	"log"
	"shopflow/analitycs/models"
	service "shopflow/analitycs/services"
	_ "time"

	"github.com/streadway/amqp"
)

type Consumer struct {
	eventService *service.EventService
}

func NewConsumer(eventService *service.EventService) *Consumer {
	return &Consumer{eventService: eventService}
}

func (c *Consumer) Start() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("analytics_events", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	forever := make(chan bool)
	go func() {
		for d := range msgs {
			var e models.Event
			if err := json.Unmarshal(d.Body, &e); err != nil {
				log.Println("JSON unmarshal error:", err)
				continue
			}

			if err := c.eventService.SaveEvent(&e); err != nil {
				log.Println("Failed to save event:", err)
			}
		}
	}()

	log.Println("RabbitMQ consumer running")
	<-forever
}
