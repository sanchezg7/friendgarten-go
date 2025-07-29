package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"thinking-of-u-go/internal/models"
	"thinking-of-u-go/internal/repositories"
)

// ExpoNotificationRequest represents the request body to send to Expo
type ExpoNotificationRequest struct {
	To    string `json:"to"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

// NotificationService interface defines methods for notification-related business logic
type NotificationService interface {
	SendNotification(userID uint, title, body string) (*models.Notification, error)
	GetNotificationByID(id uint) (*models.Notification, error)
	GetNotificationsByUserID(userID uint) ([]models.Notification, error)
	GetUnreadNotificationsByUserID(userID uint) ([]models.Notification, error)
	MarkNotificationAsRead(id uint) error
	DeleteNotification(id uint) error
	GetAllNotifications() ([]models.Notification, error)
}

// notificationService implements NotificationService interface
type notificationService struct {
	notificationRepo repositories.NotificationRepository
	userRepo         repositories.UserRepository
}

// NewNotificationService creates a new NotificationService
func NewNotificationService(
	notificationRepo repositories.NotificationRepository,
	userRepo repositories.UserRepository,
) NotificationService {
	return &notificationService{
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
	}
}

// SendNotification sends a notification to a user and stores it in the database
func (s *notificationService) SendNotification(userID uint, title, body string) (*models.Notification, error) {
	// Validate inputs
	if userID == 0 {
		return nil, errors.New("user ID cannot be zero")
	}
	if title == "" {
		return nil, errors.New("notification title cannot be empty")
	}
	if body == "" {
		return nil, errors.New("notification body cannot be empty")
	}

	// Get the user to retrieve their Expo token
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Create notification record
	notification := &models.Notification{
		UserID: userID,
		Title:  title,
		Body:   body,
		SentAt: time.Now(),
	}

	// Send notification to Expo
	success, err := s.sendToExpo(user.ExpoToken, title, body)
	if err != nil {
		return nil, fmt.Errorf("failed to send notification to Expo: %w", err)
	}

	if !success {
		return nil, errors.New("failed to send notification to Expo")
	}

	// Save notification to database
	if err := s.notificationRepo.Create(notification); err != nil {
		return nil, fmt.Errorf("failed to save notification: %w", err)
	}

	return notification, nil
}

// GetNotificationByID retrieves a notification by ID
func (s *notificationService) GetNotificationByID(id uint) (*models.Notification, error) {
	return s.notificationRepo.FindByID(id)
}

// GetNotificationsByUserID retrieves all notifications for a user
func (s *notificationService) GetNotificationsByUserID(userID uint) ([]models.Notification, error) {
	if userID == 0 {
		return nil, errors.New("user ID cannot be zero")
	}
	return s.notificationRepo.FindByUserID(userID)
}

// GetUnreadNotificationsByUserID retrieves all unread notifications for a user
func (s *notificationService) GetUnreadNotificationsByUserID(userID uint) ([]models.Notification, error) {
	if userID == 0 {
		return nil, errors.New("user ID cannot be zero")
	}
	return s.notificationRepo.GetUnreadByUserID(userID)
}

// MarkNotificationAsRead marks a notification as read
func (s *notificationService) MarkNotificationAsRead(id uint) error {
	if id == 0 {
		return errors.New("notification ID cannot be zero")
	}
	return s.notificationRepo.MarkAsRead(id)
}

// DeleteNotification deletes a notification by ID
func (s *notificationService) DeleteNotification(id uint) error {
	if id == 0 {
		return errors.New("notification ID cannot be zero")
	}
	return s.notificationRepo.Delete(id)
}

// GetAllNotifications retrieves all notifications
func (s *notificationService) GetAllNotifications() ([]models.Notification, error) {
	return s.notificationRepo.List()
}

// sendToExpo sends a notification request to the Expo push notification service
func (s *notificationService) sendToExpo(token, title, body string) (bool, error) {
	// Create the request to send to Expo
	expoReq := ExpoNotificationRequest{
		To:    token,
		Title: title,
		Body:  body,
	}

	// Convert request to JSON
	jsonData, err := json.Marshal(expoReq)
	if err != nil {
		return false, fmt.Errorf("error marshaling request: %v", err)
	}

	// Create HTTP request to Expo's push notification service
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