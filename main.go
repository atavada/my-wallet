package main

import (
	"log"
	"os"

	"github.com/atavada/my-wallet/config"
	"github.com/atavada/my-wallet/middleware"
	"github.com/atavada/my-wallet/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database
	if err := config.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer config.CloseDB()

	// Initialize Redis
	config.InitRedis()

	// Start cron job if in production
	if os.Getenv("NODE_ENV") == "production" {
		config.StartCronJob()
	}

	// Setup Gin router
	router := gin.Default()

	// Apply rate limiter middleware
	router.Use(middleware.RateLimiter())

	// Health check endpoint
	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Register routes
	routes.RegisterTransactionRoutes(router)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "5001"
	}

	log.Printf("Server is up and running on PORT: %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}