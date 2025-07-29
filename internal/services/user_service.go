package services

import (
	"errors"

	"thinking-of-u-go/internal/models"
	"thinking-of-u-go/internal/repositories"
)

// UserService interface defines methods for user-related business logic
type UserService interface {
	RegisterUser(expoToken string) (*models.User, error)
	GetUserByID(id uint) (*models.User, error)
	GetUserByExpoToken(token string) (*models.User, error)
	UpdateUser(user *models.User) error
	DeleteUser(id uint) error
	GetAllUsers() ([]models.User, error)
}

// userService implements UserService interface
type userService struct {
	userRepo repositories.UserRepository
}

// NewUserService creates a new UserService
func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// RegisterUser registers a new user with the given Expo token
func (s *userService) RegisterUser(expoToken string) (*models.User, error) {
	if expoToken == "" {
		return nil, errors.New("expo token cannot be empty")
	}

	// Check if user with this token already exists
	existingUser, err := s.userRepo.FindByExpoToken(expoToken)
	if err == nil && existingUser != nil {
		return existingUser, nil // User already exists, return it
	}

	// Create new user
	user := &models.User{
		ExpoToken: expoToken,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func (s *userService) GetUserByID(id uint) (*models.User, error) {
	return s.userRepo.FindByID(id)
}

// GetUserByExpoToken retrieves a user by Expo token
func (s *userService) GetUserByExpoToken(token string) (*models.User, error) {
	if token == "" {
		return nil, errors.New("expo token cannot be empty")
	}
	return s.userRepo.FindByExpoToken(token)
}

// UpdateUser updates an existing user
func (s *userService) UpdateUser(user *models.User) error {
	if user.ID == 0 {
		return errors.New("user ID cannot be zero")
	}
	return s.userRepo.Update(user)
}

// DeleteUser deletes a user by ID
func (s *userService) DeleteUser(id uint) error {
	if id == 0 {
		return errors.New("user ID cannot be zero")
	}
	return s.userRepo.Delete(id)
}

// GetAllUsers retrieves all users
func (s *userService) GetAllUsers() ([]models.User, error) {
	return s.userRepo.List()
}