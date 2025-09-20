package middleware

import (
	"net/http"
	"user-management/internal/services"

	"github.com/gin-gonic/gin"
)

// RequirePermission checks if the user has the required permission
func RequirePermission(permission string, permService *services.PermissionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user ID from the context (after JWT authentication)
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
			c.Abort()
			return
		}

		// Check permission for the user
		hasPermission, err := permService.UserHasPermission(userID.(uint), permission)
		if err != nil || !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
			c.Abort()
			return
		}

		// Continue with the request
		c.Next()
	}
}
