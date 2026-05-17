package main

import (
	"fmt"

	"cactro/api"
	"cactro/db"
	"cactro/kafka"
	"cactro/workers"
)

func main() {
	fmt.Println("Starting...")

	// 1. Initialize Infrastructure
	db.InitPostgres()
	db.InitRedis()
	kafka.InitKafka()

	// 2. Start Kafka Consumers (Background Workers)
	workers.StartBookingWorker()
	workers.StartEventWorker()

	// 3. Start the HTTP Server
	r := api.SetupRouter()
	fmt.Println("HTTP Server running on :8080")
	r.Run(":8080")
}
