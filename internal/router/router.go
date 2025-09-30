package router

import (
	"go-template/pkg/middlewarex"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// NewRouter creates a new Gin router and registers middleware and routes.
func NewRouter(gormDB *gorm.DB, redisClient *redis.Client) *gin.Engine {
	// Create a new Gin engine
	router := gin.New()

	// Register global middleware
	// The order is important: ErrorHandler should be first, and Logger should be early.
	router.Use(middlewarex.ErrorHandlerMiddleware())
	router.Use(middlewarex.RequestIDMiddleware())
	router.Use(middlewarex.TraceMiddleware())
	router.Use(middlewarex.LoggerMiddleware())
	router.Use(middlewarex.CorsMiddleware())

	// Add a health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// TODO: Register API v1 routes here
	// apiV1 := router.Group("/api/v1")
	// {
	// 	 // Example: userRoutes := apiV1.Group("/users")
	// 	 // userRoutes.GET("", userHandler.List)
	// }

	return router
}
