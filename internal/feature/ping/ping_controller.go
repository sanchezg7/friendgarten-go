package ping

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type Controller struct {
}

func NewController() *Controller {
	return &Controller{}
}

func (c *Controller) RegisterRoutes(router *gin.Engine) {
	router.GET("/ping/latest", setupGetLatestPing)
}

func setupGetLatestPing(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Latest notification.",
	})
}
