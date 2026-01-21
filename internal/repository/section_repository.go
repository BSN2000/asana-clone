// Package repository provides data access layer for the application.
package repository

import (
	"context"

	"asana-api/internal/models"
)

// SectionRepository defines the interface for section data operations.
type SectionRepository interface {
	// Create inserts a new section into the database.
	Create(ctx context.Context, section *models.SectionResponse) error

	// GetByID retrieves a section by its globally unique identifier.
	GetByID(ctx context.Context, gid string) (*models.SectionResponse, error)

	// List retrieves a paginated list of sections for a project.
	List(ctx context.Context, projectGID string, cursor string, limit int) ([]*models.SectionResponse, string, error)

	// Update modifies an existing section in the database.
	Update(ctx context.Context, section *models.SectionResponse) error

	// Delete removes a section from the database by its globally unique identifier.
	Delete(ctx context.Context, gid string) error
}