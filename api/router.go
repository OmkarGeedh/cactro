package api

import "github.com/gin-gonic/gin"

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		// --- User & Event Setup (no DB seeding required) ---
		api.POST("/users", CreateUserHandler)
		api.GET("/users", GetUsersHandler)
		api.POST("/events", CreateEventHandler)
		api.GET("/events", GetEventsHandler)

		// Task 1: Booking a ticket (Requires 'customer' role)
		api.POST("/events/:id/book", RequireRole("customer"), BookTicketHandler)

		// Task 2: Updating an event (Requires 'organizer' role)
		api.PUT("/events/:id", RequireRole("organizer"), UpdateEventHandler)
	}

	return r
}
