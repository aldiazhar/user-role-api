package routes

import (
	"user-management/internal/config"
	"user-management/internal/controllers"
	"user-management/internal/controllers/administrator"
	"user-management/internal/middleware"
	"user-management/internal/repositories"
	"user-management/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Accept GORM DB instead of sql.DB for permission querying
func SetupRoutes(db *gorm.DB, cfg *config.Config) *gin.Engine {
	router := gin.Default()

	permRepo := repositories.NewPermissionRepository(db)
	permService := services.NewPermissionService(permRepo)

	// Public routes
	public := router.Group("/api")
	{
		public.GET("/health", controllers.HealthCheck)
	}

	// Protected routes (require JWT auth)
	protected := router.Group("/api/administrator")
	protected.Use(middleware.JWTAuth(cfg.JWT.Secret))
	{
		protected.GET("/users", middleware.RequirePermission("user.read", permService), administrator.GetUsers)
		// protected.POST("/users", middleware.RequirePermission("user.create", permService), controllers.CreateUser)
		// protected.PUT("/users/:id", middleware.RequirePermission("user.update", permService), controllers.UpdateUser)
		// protected.DELETE("/users/:id", middleware.RequirePermission("user.delete", permService), controllers.DeleteUser)
	}

	return router
}
