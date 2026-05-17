package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

var writer *kafka.Writer

func InitKafka() {
	writer = &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092"),
		Balancer: &kafka.LeastBytes{},
	}
	fmt.Println("Kafka producer initialized.")
}

type BookingEvent struct {
	UserID  uint `json:"user_id"`
	EventID uint `json:"event_id"`
}

type EventUpdate struct {
	EventID uint `json:"event_id"`
}

func PublishBooking(userID, eventID uint) {
	evt := BookingEvent{UserID: userID, EventID: eventID}
	bytes, _ := json.Marshal(evt)

	// Create topic if it doesn't exist by trying to connect to it
	err := writer.WriteMessages(context.Background(),
		kafka.Message{
			Topic: "booking_confirmations",
			Value: bytes,
			Time:  time.Now(),
		},
	)
	if err != nil {
		log.Printf("Failed to write booking event: %v", err)
	} else {
		fmt.Printf("Published BookingEvent for User %d, Event %d\n", userID, eventID)
	}
}

func PublishEventUpdate(eventID uint) {
	evt := EventUpdate{EventID: eventID}
	bytes, _ := json.Marshal(evt)

	err := writer.WriteMessages(context.Background(),
		kafka.Message{
			Topic: "event_updates",
			Value: bytes,
			Time:  time.Now(),
		},
	)
	if err != nil {
		log.Printf("Failed to write event update: %v", err)
	} else {
		fmt.Printf("Published EventUpdate for Event %d\n", eventID)
	}
}
