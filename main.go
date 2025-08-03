package main

import "fmt"
import (
	"github.com/gin-gonic/gin"
	"net/http"
	"thinking-of-u-go/internal/feature/ping"
)

func main() {
	fmt.Println("Hello, world!")
	router := gin.Default()
	router.GET("/health-check", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Service is up.",
		})
	})

	pingController := ping.NewController()
	pingController.RegisterRoutes(router)
	router.Run(":8080")
}
