// Package repository provides data access layer for the application.
package repository

import (
	"context"

	"asana-api/internal/models"
)

// ProjectRepository defines the interface for project data operations.
type ProjectRepository interface {
	// Create inserts a new project into the database.
	Create(ctx context.Context, project *models.ProjectResponse) error

	// GetByID retrieves a project by its globally unique identifier.
	GetByID(ctx context.Context, gid string) (*models.ProjectResponse, error)

	// List retrieves a paginated list of projects.
	// Returns projects, next cursor for pagination, and any error.
	List(ctx context.Context, workspaceGID string, archived *bool, cursor string, limit int) ([]*models.ProjectResponse, string, error)

	// Update modifies an existing project in the database.
	Update(ctx context.Context, project *models.ProjectResponse) error

	// Delete removes a project from the database by its globally unique identifier.
	Delete(ctx context.Context, gid string) error

	// AddTask adds a task to a project.
	AddTask(ctx context.Context, projectGID, taskGID string) error

	// RemoveTask removes a task from a project.
	RemoveTask(ctx context.Context, projectGID, taskGID string) error

	// ListSections retrieves sections in a project with pagination.
	ListSections(ctx context.Context, projectGID, cursor string, limit int) ([]*models.SectionCompact, string, error)

	// CreateSection creates a new section in a project.
	CreateSection(ctx context.Context, projectGID string, section *models.SectionCompact) error

	// ListProjectMemberships retrieves project memberships with pagination.
	ListProjectMemberships(ctx context.Context, projectGID, cursor string, limit int) ([]*models.ProjectMembershipCompact, string, error)

	// ListStatusUpdates retrieves project status updates with pagination.
	ListStatusUpdates(ctx context.Context, projectGID, cursor string, limit int) ([]*models.ProjectStatusCompact, string, error)
}