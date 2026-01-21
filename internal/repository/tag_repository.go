// Package repository provides data access layer for the application.
package repository

import (
	"context"

	"asana-api/internal/models"
)

// TagRepository defines the interface for tag data operations.
type TagRepository interface {
	// Create inserts a new tag into the database.
	Create(ctx context.Context, tag *models.TagResponse) error

	// GetByID retrieves a tag by its globally unique identifier.
	GetByID(ctx context.Context, gid string) (*models.TagResponse, error)

	// List retrieves a paginated list of tags for a workspace.
	List(ctx context.Context, workspaceGID string, cursor string, limit int) ([]*models.TagResponse, string, error)

	// Update modifies an existing tag in the database.
	Update(ctx context.Context, tag *models.TagResponse) error

	// Delete removes a tag from the database by its globally unique identifier.
	Delete(ctx context.Context, gid string) error
}