package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ExpoRequest represents the request body to send to Expo
type ExpoRequest struct {
	To    string `json:"to"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

// TokenRequest represents the incoming request with a token
type TokenRequest struct {
	Token string `json:"token" binding:"required"`
}

func main() {
	fmt.Println("Starting REST server for Expo token testing...")

	// Initialize Gin router
	router := gin.Default()

	// Define the endpoint for sending a token to Expo
	router.POST("/send-to-expo", func(c *gin.Context) {
		var tokenReq TokenRequest

		// Bind JSON request to the TokenRequest struct
		//if err := c.ShouldBindJSON(&tokenReq); err != nil {
		//	c.JSON(http.StatusBadRequest, gin.H{
		//		"error": "Invalid request format or missing token",
		//	})
		//	return
		//}

		// Create the request to send to Expo
		expoReq := ExpoRequest{
			//To:    tokenReq.Token,
			To:    "ExponentPushToken[rf1_IBCb4AXyO37vRqGiyv]",
			Title: "Test Notification",
			Body:  "This is a test notification sent from your Go server",
		}

		// Send the request to Expo
		success, err := sendToExpo(expoReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to send notification to Expo",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": success,
			"message": "Request sent to Expo",
			"token":   tokenReq.Token,
		})
	})

	// Start the server
	log.Println("Server running on http://localhost:8080")
	router.Run(":8080")
}

// sendToExpo sends a notification request to the Expo push notification service
func sendToExpo(req ExpoRequest) (bool, error) {
	// Convert request to JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		return false, fmt.Errorf("error marshaling request: %v", err)
	}

	// Create HTTP request to Expo's push notification service
	// Note: In a production environment, you might want to use Expo's official SDK
	response, err := http.Post(
		"https://exp.host/--/api/v2/push/send",
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	if err != nil {
		return false, fmt.Errorf("error sending request to Expo: %v", err)
	}
	defer response.Body.Close()

	// Check if the request was successful
	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("received non-OK response from Expo: %d", response.StatusCode)
	}

	return true, nil
}
