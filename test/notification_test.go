package test

import (
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/cucumber/godog/colors"
	"thinking-of-u-go/internal/models"
	"thinking-of-u-go/internal/services"
)

// Mock HTTP client for testing
type mockHTTPClient struct {
	DoFunc func(req *http.Request) (*http.Response, error)
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if m.DoFunc != nil {
		return m.DoFunc(req)
	}
	return &http.Response{StatusCode: http.StatusOK}, nil
}

// Mock User Repository
type mockUserRepository struct {
	users map[uint]*models.User
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users: make(map[uint]*models.User),
	}
}

func (m *mockUserRepository) FindByID(id uint) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *mockUserRepository) FindByExpoToken(token string) (*models.User, error) {
	for _, user := range m.users {
		if user.ExpoToken == token {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

// Implement other methods required by the UserRepository interface with empty implementations
func (m *mockUserRepository) Create(user *models.User) error {
	return nil
}

func (m *mockUserRepository) FindByEmail(email string) (*models.User, error) {
	return nil, nil
}

func (m *mockUserRepository) Update(user *models.User) error {
	return nil
}

func (m *mockUserRepository) Delete(id uint) error {
	return nil
}

func (m *mockUserRepository) List() ([]models.User, error) {
	return nil, nil
}

// Mock Notification Repository
type mockNotificationRepository struct {
	notifications map[uint]*models.Notification
	nextID        uint
	createdNotif  *models.Notification
}

func newMockNotificationRepository() *mockNotificationRepository {
	return &mockNotificationRepository{
		notifications: make(map[uint]*models.Notification),
		nextID:        1,
	}
}

func (m *mockNotificationRepository) Create(notification *models.Notification) error {
	notification.ID = m.nextID
	m.nextID++
	m.notifications[notification.ID] = notification
	m.createdNotif = notification
	return nil
}

func (m *mockNotificationRepository) FindByID(id uint) (*models.Notification, error) {
	notification, exists := m.notifications[id]
	if !exists {
		return nil, errors.New("notification not found")
	}
	return notification, nil
}

func (m *mockNotificationRepository) FindByUserID(userID uint) ([]models.Notification, error) {
	var result []models.Notification
	for _, notification := range m.notifications {
		if notification.UserID == userID {
			result = append(result, *notification)
		}
	}
	return result, nil
}

func (m *mockNotificationRepository) Update(notification *models.Notification) error {
	m.notifications[notification.ID] = notification
	return nil
}

func (m *mockNotificationRepository) Delete(id uint) error {
	delete(m.notifications, id)
	return nil
}

func (m *mockNotificationRepository) List() ([]models.Notification, error) {
	var result []models.Notification
	for _, notification := range m.notifications {
		result = append(result, *notification)
	}
	return result, nil
}

func (m *mockNotificationRepository) MarkAsRead(id uint) error {
	notification, exists := m.notifications[id]
	if !exists {
		return errors.New("notification not found")
	}
	notification.MarkAsRead()
	return nil
}

func (m *mockNotificationRepository) GetUnreadByUserID(userID uint) ([]models.Notification, error) {
	var result []models.Notification
	for _, notification := range m.notifications {
		if notification.UserID == userID && !notification.IsRead() {
			result = append(result, *notification)
		}
	}
	return result, nil
}

// NotificationTestSuite holds the test state
type NotificationTestSuite struct {
	userRepo         *mockUserRepository
	notificationRepo *mockNotificationRepository
	service          services.NotificationService
	err              error
}

func (s *NotificationTestSuite) aUserWithIDExistsInTheSystem(id int) error {
	user := &models.User{
		ID:        uint(id),
		ExpoToken: "ExampleExpoToken",
	}
	s.userRepo.users[uint(id)] = user
	return nil
}

func (s *NotificationTestSuite) aUserWithIDDoesNotExistInTheSystem(id int) error {
	// Ensure the user doesn't exist in our mock repository
	delete(s.userRepo.users, uint(id))
	return nil
}

func (s *NotificationTestSuite) iScheduleANotificationWithTitleAndBody(title, body string) error {
	_, s.err = s.service.SendNotification(1, title, body)
	return nil
}

func (s *NotificationTestSuite) theNotificationShouldBeStoredInTheRepository() error {
	if s.err != nil {
		return fmt.Errorf("expected no error, got: %v", s.err)
	}
	
	if s.notificationRepo.createdNotif == nil {
		return errors.New("no notification was created")
	}
	
	return nil
}

func (s *NotificationTestSuite) theNotificationShouldHaveTheCorrectUserIDTitleAndBody() error {
	if s.notificationRepo.createdNotif == nil {
		return errors.New("no notification was created")
	}
	
	if s.notificationRepo.createdNotif.UserID != 1 {
		return fmt.Errorf("expected UserID 1, got %d", s.notificationRepo.createdNotif.UserID)
	}
	
	if s.notificationRepo.createdNotif.Title != "Test Notification" {
		return fmt.Errorf("expected Title 'Test Notification', got '%s'", s.notificationRepo.createdNotif.Title)
	}
	
	if s.notificationRepo.createdNotif.Body != "This is a test notification" {
		return fmt.Errorf("expected Body 'This is a test notification', got '%s'", s.notificationRepo.createdNotif.Body)
	}
	
	return nil
}

func (s *NotificationTestSuite) theNotificationShouldHaveASentAtTimestamp() error {
	if s.notificationRepo.createdNotif == nil {
		return errors.New("no notification was created")
	}
	
	if s.notificationRepo.createdNotif.SentAt.IsZero() {
		return errors.New("SentAt timestamp is zero")
	}
	
	// Check that SentAt is not too far in the past or future
	now := time.Now()
	diff := now.Sub(s.notificationRepo.createdNotif.SentAt)
	if diff < -time.Second || diff > time.Minute {
		return fmt.Errorf("SentAt timestamp is not within expected range: %v", s.notificationRepo.createdNotif.SentAt)
	}
	
	return nil
}

func (s *NotificationTestSuite) iShouldReceiveAnError(expectedError string) error {
	if s.err == nil {
		return errors.New("expected an error but got none")
	}
	
	if s.err.Error() != expectedError {
		return fmt.Errorf("expected error '%s', got '%s'", expectedError, s.err.Error())
	}
	
	return nil
}

func (s *NotificationTestSuite) iShouldReceiveAnErrorContaining(errorSubstring string) error {
	if s.err == nil {
		return errors.New("expected an error but got none")
	}
	
	if !strings.Contains(s.err.Error(), errorSubstring) {
		return fmt.Errorf("expected error containing '%s', got '%s'", errorSubstring, s.err.Error())
	}
	
	return nil
}

func InitializeScenario(ctx *godog.ScenarioContext) {
	suite := &NotificationTestSuite{
		userRepo:         newMockUserRepository(),
		notificationRepo: newMockNotificationRepository(),
	}
	
	// Create the notification service with our mock repositories
	suite.service = services.NewNotificationService(suite.notificationRepo, suite.userRepo)
	
	// Register step definitions
	ctx.Step(`^a user with ID (\d+) exists in the system$`, suite.aUserWithIDExistsInTheSystem)
	ctx.Step(`^a user with ID (\d+) does not exist in the system$`, suite.aUserWithIDDoesNotExistInTheSystem)
	ctx.Step(`^I schedule a notification with title "([^"]*)" and body "([^"]*)"$`, suite.iScheduleANotificationWithTitleAndBody)
	ctx.Step(`^the notification should be stored in the repository$`, suite.theNotificationShouldBeStoredInTheRepository)
	ctx.Step(`^the notification should have the correct user ID, title, and body$`, suite.theNotificationShouldHaveTheCorrectUserIDTitleAndBody)
	ctx.Step(`^the notification should have a sent_at timestamp$`, suite.theNotificationShouldHaveASentAtTimestamp)
	ctx.Step(`^I should receive an error "([^"]*)"$`, suite.iShouldReceiveAnError)
	ctx.Step(`^I should receive an error containing "([^"]*)"$`, suite.iShouldReceiveAnErrorContaining)
}

func TestMain(m *testing.M) {
	opts := godog.Options{
		Format:        "pretty",
		Paths:         []string{"features"},
		Randomize:     time.Now().UTC().UnixNano(),
		StopOnFailure: false,
		Output:        colors.Colored(os.Stdout),
	}

	flag.Parse()
	opts.Paths = flag.Args()

	status := godog.TestSuite{
		Name:                 "notification_scheduling",
		ScenarioInitializer:  InitializeScenario,
		Options:              &opts,
	}.Run()

	os.Exit(status)
}