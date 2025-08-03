package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"net/http"
	"thinking-of-u-go/internal/feature/ping"
)

type Product struct {
	gorm.Model
	Code  string
	Price uint
}

func main() {
	_, err := gorm.Open(postgres.Open("host=localhost port=5432 user=postgres password=<PASSWORD> dbname=thinkingofudb sslmode=disable"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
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
