package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"cactro/db"
	"cactro/kafka"

	kafkago "github.com/segmentio/kafka-go"
)

func StartEventWorker() {
	fmt.Println("Started Kafka Consumer: Event Worker")

	go func() {
		for {
			r := kafkago.NewReader(kafkago.ReaderConfig{
				Brokers:   []string{"localhost:9092"},
				Topic:     "event_updates",
				Partition: 0,
				MinBytes:  10e3,
				MaxBytes:  10e6,
			})

			for {
				m, err := r.ReadMessage(context.Background())
				if err != nil {
					log.Printf("Event Worker read error: %v", err)
					r.Close()
					break
				}
				var evt kafka.EventUpdate
				json.Unmarshal(m.Value, &evt)

				users, err := db.GetCachedUsersByEvent(evt.EventID)
				if err != nil {
					log.Printf("Failed to fetch users for event %d: %v", evt.EventID, err)
					continue
				}

				fmt.Printf("\n✅ [Background Task] Notifying %d user(s) about updates to Event %d...\n", len(users), evt.EventID)
				for _, u := range users {
					fmt.Printf("   -> Sent notification to %s (%s)\n", u.Name, u.Email)
				}
			}

			log.Println("Event Worker: reconnecting to Kafka in 3 seconds...")
			time.Sleep(3 * time.Second)
		}
	}()
}
