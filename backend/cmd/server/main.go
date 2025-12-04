package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Set Gin mode based on environment
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.DebugMode)
	}

	// Initialize Gin router (Default includes Logger and Recovery middleware)
	r := gin.Default()

	// Set trusted proxies (empty means trust no proxies, which is safer)
	// In production, set this to your reverse proxy IPs
	r.SetTrustedProxies(nil)

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "School Management System API",
			"version": "0.1.0",
		})
	})

	// API v1 routes will be added here
	api := r.Group("/api/v1")
	{
		// Placeholder routes for future modules
		api.GET("/", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "School Management System API v1",
				"modules": []string{
					"auth", "users", "students", "teachers", "classes",
					"attendance", "exams", "grades", "payments", "announcements", "sync",
				},
			})
		})
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

