package db

import (
	"fmt"
	"log"

	"cactro/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitPostgres() {
	dsn := "host=localhost user=admin password=password dbname=cactro port=5433 sslmode=disable TimeZone=UTC"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto Migrate the schemas
	err = db.AutoMigrate(&models.User{}, &models.Event{}, &models.Booking{})
	if err != nil {
		log.Fatalf("Failed to auto-migrate database schemas: %v", err)
	}

	DB = db
	fmt.Println("Connected to PostgreSQL and migrated schemas.")
}
