package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"thinking-of-u-go/internal/config"
	"thinking-of-u-go/internal/handlers"
	"thinking-of-u-go/internal/repositories"
	"thinking-of-u-go/internal/services"
)

func main() {
	fmt.Println("Starting Thinking-of-U Go server with PostgreSQL support...")

	// Initialize database connection
	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	notificationRepo := repositories.NewNotificationRepository(db)

	// Initialize services
	userService := services.NewUserService(userRepo)
	notificationService := services.NewNotificationService(notificationRepo, userRepo)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	notificationHandler := handlers.NewNotificationHandler(notificationService)

	// Initialize Gin router
	router := gin.Default()

	// Register routes
	userHandler.RegisterRoutes(router)
	notificationHandler.RegisterRoutes(router)

	// Add legacy endpoint for backward compatibility
	router.POST("/send-to-expo", func(c *gin.Context) {
		var req handlers.TokenRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			// If binding fails, try to use a default token for testing
			user, err := userService.GetUserByID(1)
			if err != nil {
				c.JSON(400, gin.H{
					"error": "Invalid request format and no default user found",
				})
				return
			}
			
			notification, err := notificationService.SendNotification(
				user.ID,
				"Test Notification",
				"This is a test notification sent from your Go server",
			)
			
			if err != nil {
				c.JSON(500, gin.H{
					"error": "Failed to send notification: " + err.Error(),
				})
				return
			}
			
			c.JSON(200, gin.H{
				"success":      true,
				"message":      "Notification sent using default user",
				"notification": notification,
			})
			return
		}
		
		// Register user with the token if not exists
		user, err := userService.RegisterUser(req.Token)
		if err != nil {
			c.JSON(500, gin.H{
				"error": "Failed to register user: " + err.Error(),
			})
			return
		}
		
		// Send notification
		notification, err := notificationService.SendNotification(
			user.ID,
			"Test Notification",
			"This is a test notification sent from your Go server",
		)
		
		if err != nil {
			c.JSON(500, gin.H{
				"error": "Failed to send notification: " + err.Error(),
			})
			return
		}
		
		c.JSON(200, gin.H{
			"success":      true,
			"message":      "Notification sent successfully",
			"notification": notification,
		})
	})

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start the server
	log.Printf("Server running on http://localhost:%s", port)
	router.Run(":" + port)
}
