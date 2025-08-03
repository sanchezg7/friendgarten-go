package main

import "fmt"
import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func main() {
	fmt.Println("Hello, world!")
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello World!")
	})
	router.Run(":8080")
}
