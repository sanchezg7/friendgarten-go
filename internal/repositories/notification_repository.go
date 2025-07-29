package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"thinking-of-u-go/internal/models"
)

// NotificationRepository interface defines methods for Notification model operations
type NotificationRepository interface {
	Create(notification *models.Notification) error
	FindByID(id uint) (*models.Notification, error)
	FindByUserID(userID uint) ([]models.Notification, error)
	Update(notification *models.Notification) error
	Delete(id uint) error
	List() ([]models.Notification, error)
	MarkAsRead(id uint) error
	GetUnreadByUserID(userID uint) ([]models.Notification, error)
}

// notificationRepository implements NotificationRepository interface
type notificationRepository struct {
	db *gorm.DB
}

// NewNotificationRepository creates a new NotificationRepository
func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

// Create adds a new notification to the database
func (r *notificationRepository) Create(notification *models.Notification) error {
	// Set SentAt to current time if not already set
	if notification.SentAt.IsZero() {
		notification.SentAt = time.Now()
	}
	return r.db.Create(notification).Error
}

// FindByID finds a notification by ID
func (r *notificationRepository) FindByID(id uint) (*models.Notification, error) {
	var notification models.Notification
	result := r.db.First(&notification, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("notification not found")
		}
		return nil, result.Error
	}
	return &notification, nil
}

// FindByUserID finds all notifications for a specific user
func (r *notificationRepository) FindByUserID(userID uint) ([]models.Notification, error) {
	var notifications []models.Notification
	result := r.db.Where("user_id = ?", userID).Order("sent_at DESC").Find(&notifications)
	return notifications, result.Error
}

// Update updates an existing notification
func (r *notificationRepository) Update(notification *models.Notification) error {
	return r.db.Save(notification).Error
}

// Delete removes a notification by ID
func (r *notificationRepository) Delete(id uint) error {
	return r.db.Delete(&models.Notification{}, id).Error
}

// List returns all notifications
func (r *notificationRepository) List() ([]models.Notification, error) {
	var notifications []models.Notification
	result := r.db.Find(&notifications)
	return notifications, result.Error
}

// MarkAsRead marks a notification as read
func (r *notificationRepository) MarkAsRead(id uint) error {
	notification, err := r.FindByID(id)
	if err != nil {
		return err
	}

	if notification.IsRead() {
		return nil // Already read, no need to update
	}

	notification.MarkAsRead()
	return r.Update(notification)
}

// GetUnreadByUserID gets all unread notifications for a user
func (r *notificationRepository) GetUnreadByUserID(userID uint) ([]models.Notification, error) {
	var notifications []models.Notification
	result := r.db.Where("user_id = ? AND read_at IS NULL", userID).
		Order("sent_at DESC").
		Find(&notifications)
	return notifications, result.Error
}