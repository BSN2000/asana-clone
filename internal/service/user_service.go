// Package service provides business logic for the application.
package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"asana-api/internal/models"
	"asana-api/internal/repository"
)

// UserService provides business logic for user operations.
type UserService struct {
	userRepo repository.UserRepository
}

// NewUserService creates a new user service with dependency injection.
func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user with validation.
func (s *UserService) CreateUser(ctx context.Context, user *models.UserResponse) error {
	if err := s.validateUserForCreation(user); err != nil {
		return fmt.Errorf("user validation failed: %w", err)
	}

	// Set default values if not provided
	if user.ResourceType == "" {
		user.ResourceType = "user"
	}

	return s.userRepo.Create(ctx, user)
}

// GetUserByID retrieves a user by their globally unique identifier.
func (s *UserService) GetUserByID(ctx context.Context, gid string) (*models.UserResponse, error) {
	if err := s.validateGID(gid); err != nil {
		return nil, fmt.Errorf("invalid user GID: %w", err)
	}

	user, err := s.userRepo.GetByID(ctx, gid)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByEmail retrieves a user by their email address.
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*models.UserResponse, error) {
	if err := s.validateEmail(email); err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return user, nil
}

// ListUsers retrieves a paginated list of users.
func (s *UserService) ListUsers(ctx context.Context, workspaceGID string, cursor string, limit int) ([]*models.UserResponse, string, error) {
	if limit <= 0 {
		limit = 50 // Default limit
	}
	if limit > 100 {
		limit = 100 // Maximum limit
	}

	// Validate workspace GID if provided
	if workspaceGID != "" {
		if err := s.validateGID(workspaceGID); err != nil {
			return nil, "", fmt.Errorf("invalid workspace GID: %w", err)
		}
	}

	users, nextCursor, err := s.userRepo.List(ctx, workspaceGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list users: %w", err)
	}

	return users, nextCursor, nil
}

// UpdateUser updates an existing user with validation.
func (s *UserService) UpdateUser(ctx context.Context, user *models.UserResponse) error {
	if err := s.validateUserForUpdate(user); err != nil {
		return fmt.Errorf("user validation failed: %w", err)
	}

	return s.userRepo.Update(ctx, user)
}

// DeleteUser deletes a user by their globally unique identifier.
func (s *UserService) DeleteUser(ctx context.Context, gid string) error {
	if err := s.validateGID(gid); err != nil {
		return fmt.Errorf("invalid user GID: %w", err)
	}

	return s.userRepo.Delete(ctx, gid)
}

// validateUserForCreation validates a user before creation.
func (s *UserService) validateUserForCreation(user *models.UserResponse) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}

	if err := s.validateGID(user.GID); err != nil {
		return fmt.Errorf("invalid user GID: %w", err)
	}

	if strings.TrimSpace(user.Name) == "" {
		return errors.New("user name is required")
	}

	if user.Email != "" {
		if err := s.validateEmail(user.Email); err != nil {
			return fmt.Errorf("invalid email: %w", err)
		}
	}

	return nil
}

// validateUserForUpdate validates a user before update.
func (s *UserService) validateUserForUpdate(user *models.UserResponse) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}

	if err := s.validateGID(user.GID); err != nil {
		return fmt.Errorf("invalid user GID: %w", err)
	}

	// For updates, validate individual fields if provided
	if user.Name != "" && strings.TrimSpace(user.Name) == "" {
		return errors.New("user name cannot be empty")
	}

	if user.Email != "" {
		if err := s.validateEmail(user.Email); err != nil {
			return fmt.Errorf("invalid email: %w", err)
		}
	}

	return nil
}

// validateEmail validates an email address format.
func (s *UserService) validateEmail(email string) error {
	if strings.TrimSpace(email) == "" {
		return errors.New("email cannot be empty")
	}

	// Basic email regex validation
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return errors.New("invalid email format")
	}

	return nil
}

// validateGID validates that a GID is not empty and properly formatted.
func (s *UserService) validateGID(gid string) error {
	if strings.TrimSpace(gid) == "" {
		return errors.New("GID cannot be empty")
	}

	// Basic GID validation - should not contain spaces and be reasonable length
	if len(gid) > 255 {
		return errors.New("GID is too long")
	}

	if strings.Contains(gid, " ") {
		return errors.New("GID cannot contain spaces")
	}

	return nil
}