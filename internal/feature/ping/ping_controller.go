package ping

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

type Controller struct {
	db *gorm.DB
}

func NewController(db *gorm.DB) *Controller {
	return &Controller{db}
}

func (c *Controller) RegisterRoutes(router *gin.Engine) {
	router.GET("/ping/latest", setupGetLatestPing)
	router.GET("/ping", getAllPings)
}

func setupGetLatestPing(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Latest notification.",
	})
}

func getAllPings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "All notifications.",
	})
}
