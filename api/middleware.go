package api

import (
	"net/http"
	"strconv"

	"cactro/db"
	"cactro/models"

	"github.com/gin-gonic/gin"
)

// RequireRole is a middleware that enforces RBAC based on the user's role.
// For demonstration purposes, this uses simple Headers: X-User-ID and X-Role.
func RequireRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.GetHeader("X-User-ID")
		role := c.GetHeader("X-Role")

		if userIDStr == "" || role == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication headers (X-User-ID, X-Role) missing"})
			c.Abort()
			return
		}

		// Enforce RBAC
		if role != requiredRole {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: You do not have the required role (" + requiredRole + ")"})
			c.Abort()
			return
		}

		// Ensure user actually exists in the DB
		var user models.User
		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid User ID format"})
			c.Abort()
			return
		}

		if err := db.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			c.Abort()
			return
		}

		// Ensure passed role matches DB role
		if user.Role != role {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: DB Role mismatch"})
			c.Abort()
			return
		}

		// Store user in context for handlers to use
		c.Set("user", user)
		c.Next()
	}
}
