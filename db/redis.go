package db

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"cactro/models"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client
var Ctx = context.Background()

func InitRedis() {
	RDB = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	_, err := RDB.Ping(Ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	fmt.Println("Connected to Redis.")
}

// GetCachedUsersByEvent fetches user objects for an event from Redis,
// or queries the database if not found and updates the cache.
func GetCachedUsersByEvent(eventID uint) ([]models.User, error) {
	cacheKey := fmt.Sprintf("event:%d:users", eventID)

	val, err := RDB.Get(Ctx, cacheKey).Result()
	if err == nil {
		// Cache hit
		var users []models.User
		err = json.Unmarshal([]byte(val), &users)
		if err == nil {
			return users, nil
		}
	}

	// Cache miss or error unmarshaling, fetch from DB
	var bookings []models.Booking
	if err := DB.Preload("User").Where("event_id = ?", eventID).Find(&bookings).Error; err != nil {
		return nil, err
	}

	var users []models.User
	for _, b := range bookings {
		users = append(users, b.User)
	}

	// Update cache
	userJSON, err := json.Marshal(users)
	if err == nil {
		RDB.Set(Ctx, cacheKey, userJSON, 10*time.Minute)
	}

	return users, nil
}
