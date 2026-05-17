package api

import (
	"net/http"
	"strconv"
	"time"

	"cactro/db"
	"cactro/kafka"
	"cactro/models"

	"github.com/gin-gonic/gin"
)

// BookTicketHandler handles Task 1
func BookTicketHandler(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := strconv.Atoi(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	userInter, _ := c.Get("user")
	user := userInter.(models.User)

	// Verify Event exists
	var event models.Event
	if err := db.DB.First(&event, eventID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	// Create booking
	booking := models.Booking{UserID: user.ID, EventID: event.ID}
	if err := db.DB.Create(&booking).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create booking"})
		return
	}

	// Dispatch background task
	kafka.PublishBooking(user.ID, event.ID)

	c.JSON(http.StatusOK, gin.H{
		"message":    "Booking successful! Confirmation email is being sent in the background.",
		"booking_id": booking.ID,
	})
}

// UpdateEventHandler handles Task 2
func UpdateEventHandler(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := strconv.Atoi(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	var requestBody struct {
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Verify Event exists
	var event models.Event
	if err := db.DB.First(&event, eventID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	// Update the event
	event.Description = requestBody.Description
	db.DB.Save(&event)

	// Dispatch background task to notify users
	kafka.PublishEventUpdate(event.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Event updated successfully! Booked users are being notified in the background.",
		"event":   event,
	})
}

// CreateUserHandler creates a new user (customer or organizer) via API — no DB seeding needed.
func CreateUserHandler(c *gin.Context) {
	var body struct {
		Name  string `json:"name"  binding:"required"`
		Email string `json:"email" binding:"required"`
		Role  string `json:"role"  binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.Role != "customer" && body.Role != "organizer" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role must be 'customer' or 'organizer'"})
		return
	}

	user := models.User{Name: body.Name, Email: body.Email, Role: body.Role}
	if err := db.DB.Where(models.User{Email: body.Email}).FirstOrCreate(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	// Ensure role is up-to-date if the record already existed
	db.DB.Model(&user).Update("role", body.Role)

	c.JSON(http.StatusCreated, gin.H{"message": "User created", "user": user})
}

// CreateEventHandler creates a new event via API — no DB seeding needed.
func CreateEventHandler(c *gin.Context) {
	var body struct {
		Title       string `json:"title"       binding:"required"`
		Description string `json:"description"`
		Date        string `json:"date"` // RFC3339, e.g. "2026-06-15T10:00:00Z"
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event := models.Event{Title: body.Title, Description: body.Description}
	if body.Date != "" {
		parsedDate, err := time.Parse(time.RFC3339, body.Date)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format, use RFC3339 (e.g. 2026-06-15T10:00:00Z)"})
			return
		}
		event.Date = parsedDate
	}

	if err := db.DB.Create(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Event created", "event": event})
}

// GetUsersHandler lists all users.
func GetUsersHandler(c *gin.Context) {
	var users []models.User
	db.DB.Find(&users)
	c.JSON(http.StatusOK, users)
}

// GetEventsHandler lists all events.
func GetEventsHandler(c *gin.Context) {
	var events []models.Event
	db.DB.Find(&events)
	c.JSON(http.StatusOK, events)
}
