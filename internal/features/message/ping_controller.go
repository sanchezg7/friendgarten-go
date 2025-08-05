package message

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
	router.POST("/messages", c.scheduleMessage)
}

func setupGetLatestPing(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Latest notification.",
	})
}

func getAllPings(c *gin.Context) {
	// GORM perform write (create/update/delete) operations run inside a transaction to ensure data consistency
	// By default
	c.JSON(http.StatusOK, gin.H{
		"message": "All notifications.",
	})
}

// ScheduleMessageRequest represents the JSON request body
type ScheduleMessageRequest struct {
	Title string `json:"title" binding:"required"`
	Body  string `json:"body" binding:"required"`
	To    string `json:"to" binding:"required"`
	From  string `json:"from" binding:"required"`
}

func (c *Controller) scheduleMessage(ctx *gin.Context) {
	var request ScheduleMessageRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	msg := Msg{
		Title: request.Title,
		Body:  request.Body,
		To:    request.To,
		From:  request.From,
	}

	result := c.db.Create(&msg)
	if result.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create message",
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Message created successfully",
		"data":    msg,
	})
}
