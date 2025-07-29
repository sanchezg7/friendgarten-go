package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"thinking-of-u-go/internal/services"
)

// NotificationRequest represents the request to send a notification
type NotificationRequest struct {
	UserID uint   `json:"user_id" binding:"required"`
	Title  string `json:"title" binding:"required"`
	Body   string `json:"body" binding:"required"`
}

// NotificationHandler handles HTTP requests related to notifications
type NotificationHandler struct {
	notificationService services.NotificationService
}

// NewNotificationHandler creates a new NotificationHandler
func NewNotificationHandler(notificationService services.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notificationService,
	}
}

// SendNotification handles sending a notification to a user
func (h *NotificationHandler) SendNotification(c *gin.Context) {
	var req NotificationRequest

	// Bind JSON request to the NotificationRequest struct
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format or missing required fields",
		})
		return
	}

	// Send notification using service
	notification, err := h.notificationService.SendNotification(req.UserID, req.Title, req.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to send notification: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Notification sent successfully",
		"notification": notification,
	})
}

// GetNotification retrieves a notification by ID
func (h *NotificationHandler) GetNotification(c *gin.Context) {
	// Get notification ID from URL parameter
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid notification ID",
		})
		return
	}

	// Get notification from service
	notification, err := h.notificationService.GetNotificationByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Notification not found: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, notification)
}

// GetUserNotifications retrieves all notifications for a user
func (h *NotificationHandler) GetUserNotifications(c *gin.Context) {
	// Get user ID from URL parameter
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	// Get notifications from service
	notifications, err := h.notificationService.GetNotificationsByUserID(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve notifications: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, notifications)
}

// GetUnreadNotifications retrieves all unread notifications for a user
func (h *NotificationHandler) GetUnreadNotifications(c *gin.Context) {
	// Get user ID from URL parameter
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	// Get unread notifications from service
	notifications, err := h.notificationService.GetUnreadNotificationsByUserID(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve unread notifications: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, notifications)
}

// MarkAsRead marks a notification as read
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	// Get notification ID from URL parameter
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid notification ID",
		})
		return
	}

	// Mark notification as read
	if err := h.notificationService.MarkNotificationAsRead(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to mark notification as read: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Notification marked as read",
	})
}

// DeleteNotification deletes a notification
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	// Get notification ID from URL parameter
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid notification ID",
		})
		return
	}

	// Delete notification
	if err := h.notificationService.DeleteNotification(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete notification: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Notification deleted successfully",
	})
}

// GetAllNotifications retrieves all notifications
func (h *NotificationHandler) GetAllNotifications(c *gin.Context) {
	notifications, err := h.notificationService.GetAllNotifications()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve notifications: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, notifications)
}

// RegisterRoutes registers the notification routes
func (h *NotificationHandler) RegisterRoutes(router *gin.Engine) {
	notificationGroup := router.Group("/notifications")
	{
		notificationGroup.POST("/send", h.SendNotification)
		notificationGroup.GET("/:id", h.GetNotification)
		notificationGroup.GET("/user/:user_id", h.GetUserNotifications)
		notificationGroup.GET("/user/:user_id/unread", h.GetUnreadNotifications)
		notificationGroup.PUT("/:id/read", h.MarkAsRead)
		notificationGroup.DELETE("/:id", h.DeleteNotification)
		notificationGroup.GET("", h.GetAllNotifications)
	}
}