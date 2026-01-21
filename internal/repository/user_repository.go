// Package repository provides data access layer for the application.
package repository

import (
	"context"

	"asana-api/internal/models"
)

// UserRepository defines the interface for user data operations.
type UserRepository interface {
	// Create inserts a new user into the database.
	Create(ctx context.Context, user *models.UserResponse) error

	// GetByID retrieves a user by their globally unique identifier.
	GetByID(ctx context.Context, gid string) (*models.UserResponse, error)

	// GetByEmail retrieves a user by their email address.
	GetByEmail(ctx context.Context, email string) (*models.UserResponse, error)

	// List retrieves a paginated list of users.
	// Returns users, next cursor for pagination, and any error.
	List(ctx context.Context, workspaceGID string, cursor string, limit int) ([]*models.UserResponse, string, error)

	// Update modifies an existing user in the database.
	Update(ctx context.Context, user *models.UserResponse) error

	// Delete removes a user from the database by their globally unique identifier.
	Delete(ctx context.Context, gid string) error
}