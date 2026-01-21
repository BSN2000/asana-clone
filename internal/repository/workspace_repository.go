// Package repository provides data access layer for the application.
package repository

import (
	"context"

	"asana-api/internal/models"
)

// WorkspaceRepository defines the interface for workspace data operations.
type WorkspaceRepository interface {
	// Create inserts a new workspace into the database.
	Create(ctx context.Context, workspace *models.WorkspaceResponse) error

	// GetByID retrieves a workspace by its globally unique identifier.
	GetByID(ctx context.Context, gid string) (*models.WorkspaceResponse, error)

	// List retrieves a paginated list of workspaces.
	// Returns workspaces, next cursor for pagination, and any error.
	List(ctx context.Context, cursor string, limit int) ([]*models.WorkspaceResponse, string, error)

	// Update modifies an existing workspace in the database.
	Update(ctx context.Context, workspace *models.WorkspaceResponse) error

	// Delete removes a workspace from the database by its globally unique identifier.
	Delete(ctx context.Context, gid string) error

	// ListProjects retrieves projects in a workspace with pagination.
	ListProjects(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.ProjectCompact, string, error)

	// ListUsers retrieves users in a workspace with pagination.
	ListUsers(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.UserCompact, string, error)

	// AddUser adds a user to a workspace.
	AddUser(ctx context.Context, workspaceGID, userGID string) error

	// RemoveUser removes a user from a workspace.
	RemoveUser(ctx context.Context, workspaceGID, userGID string) error

	// ListCustomFields retrieves custom fields in a workspace with pagination.
	ListCustomFields(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.CustomFieldCompact, string, error)
}