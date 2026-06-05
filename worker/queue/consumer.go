package queue

import (
	"encoding/json"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Handler func(event S3Event) error

func Consume(url string, handler Handler) {
	for {
		if err := consume(url, handler); err != nil {
			log.Printf("RabbitMQ error: %v — retrying in 5s", err)
			time.Sleep(5 * time.Second)
		}
	}
}

func consume(url string, handler Handler) error {
	conn, err := amqp.Dial(url)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(
		"minio-events", "direct", true, false, false, false, nil,
	); err != nil {
		return err
	}

	q, err := ch.QueueDeclare("minio-events-q", true, false, false, false, nil)
	if err != nil {
		return err
	}

	if err := ch.QueueBind(q.Name, "bucketevents", "minio-events", false, nil); err != nil {
		return err
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	log.Println("Worker ready, waiting for events...")

	for msg := range msgs {
		log.Printf("[raw event] %s", msg.Body)
		var event S3Event
		if err := json.Unmarshal(msg.Body, &event); err != nil {
			log.Printf("Failed to parse event: %v", err)
			msg.Nack(false, false)
			continue
		}
		if err := handler(event); err != nil {
			log.Printf("Handler error: %v", err)
			msg.Nack(false, true) // requeue
		} else {
			msg.Ack(false)
		}
	}

	return nil
}
