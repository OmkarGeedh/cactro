package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"cactro/db"
	"cactro/kafka"
	"cactro/models"

	kafkago "github.com/segmentio/kafka-go"
)

func StartBookingWorker() {
	fmt.Println("Started Kafka Consumer: Booking Worker")

	go func() {
		for {
			r := kafkago.NewReader(kafkago.ReaderConfig{
				Brokers:   []string{"localhost:9092"},
				Topic:     "booking_confirmations",
				Partition: 0,
				MinBytes:  10e3,
				MaxBytes:  10e6,
			})

			for {
				m, err := r.ReadMessage(context.Background())
				if err != nil {
					log.Printf("Booking Worker read error: %v", err)
					r.Close()
					break
				}
				var evt kafka.BookingEvent
				json.Unmarshal(m.Value, &evt)

				var user models.User
				var event models.Event
				db.DB.First(&user, evt.UserID)
				db.DB.First(&event, evt.EventID)

				fmt.Printf("\n✅ [Background Task] Sending booking confirmation email to %s (%s) for Event '%s'\n", user.Name, user.Email, event.Title)
			}

			log.Println("Booking Worker: reconnecting to Kafka in 3 seconds...")
			time.Sleep(3 * time.Second)
		}
	}()
}
