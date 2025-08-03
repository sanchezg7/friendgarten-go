package main

import "fmt"
import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func main() {
	fmt.Println("Hello, world!")
	router := gin.Default()
	router.GET("/health-check", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Service is up.",
		})
	})

	router.GET("/ping/latest", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Latest notification.",
		})
	})
	router.Run(":8080")
}
