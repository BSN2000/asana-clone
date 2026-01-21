// Package service provides business logic for the application.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"asana-api/internal/models"
	"asana-api/internal/repository"
)

// WorkspaceService provides business logic for workspace operations.
type WorkspaceService struct {
	workspaceRepo repository.WorkspaceRepository
}

// NewWorkspaceService creates a new workspace service with dependency injection.
func NewWorkspaceService(workspaceRepo repository.WorkspaceRepository) *WorkspaceService {
	return &WorkspaceService{
		workspaceRepo: workspaceRepo,
	}
}

// CreateWorkspace creates a new workspace with validation.
func (s *WorkspaceService) CreateWorkspace(ctx context.Context, workspace *models.WorkspaceResponse) error {
	if err := s.validateWorkspaceForCreation(workspace); err != nil {
		return fmt.Errorf("workspace validation failed: %w", err)
	}

	// Set default values if not provided
	if workspace.ResourceType == "" {
		workspace.ResourceType = "workspace"
	}

	if workspace.EmailDomains == nil {
		workspace.EmailDomains = []string{}
	}

	return s.workspaceRepo.Create(ctx, workspace)
}

// GetWorkspaceByID retrieves a workspace by its globally unique identifier.
func (s *WorkspaceService) GetWorkspaceByID(ctx context.Context, gid string) (*models.WorkspaceResponse, error) {
	if err := s.validateGID(gid); err != nil {
		return nil, fmt.Errorf("invalid workspace GID: %w", err)
	}

	workspace, err := s.workspaceRepo.GetByID(ctx, gid)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}

	return workspace, nil
}

// ListWorkspaces retrieves a paginated list of workspaces.
func (s *WorkspaceService) ListWorkspaces(ctx context.Context, cursor string, limit int) ([]*models.WorkspaceResponse, string, error) {
	if limit <= 0 {
		limit = 50 // Default limit
	}
	if limit > 100 {
		limit = 100 // Maximum limit
	}

	workspaces, nextCursor, err := s.workspaceRepo.List(ctx, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list workspaces: %w", err)
	}

	return workspaces, nextCursor, nil
}

// UpdateWorkspace updates an existing workspace with validation.
func (s *WorkspaceService) UpdateWorkspace(ctx context.Context, workspace *models.WorkspaceResponse) error {
	if err := s.validateWorkspaceForUpdate(workspace); err != nil {
		return fmt.Errorf("workspace validation failed: %w", err)
	}

	return s.workspaceRepo.Update(ctx, workspace)
}

// DeleteWorkspace deletes a workspace by its globally unique identifier.
func (s *WorkspaceService) DeleteWorkspace(ctx context.Context, gid string) error {
	if err := s.validateGID(gid); err != nil {
		return fmt.Errorf("invalid workspace GID: %w", err)
	}

	return s.workspaceRepo.Delete(ctx, gid)
}

// validateWorkspaceForCreation validates a workspace before creation.
func (s *WorkspaceService) validateWorkspaceForCreation(workspace *models.WorkspaceResponse) error {
	if workspace == nil {
		return errors.New("workspace cannot be nil")
	}

	if err := s.validateGID(workspace.GID); err != nil {
		return fmt.Errorf("invalid workspace GID: %w", err)
	}

	if strings.TrimSpace(workspace.Name) == "" {
		return errors.New("workspace name is required")
	}

	return nil
}

// validateWorkspaceForUpdate validates a workspace before update.
func (s *WorkspaceService) validateWorkspaceForUpdate(workspace *models.WorkspaceResponse) error {
	if workspace == nil {
		return errors.New("workspace cannot be nil")
	}

	if err := s.validateGID(workspace.GID); err != nil {
		return fmt.Errorf("invalid workspace GID: %w", err)
	}

	// For updates, validate individual fields if provided
	if workspace.Name != "" && strings.TrimSpace(workspace.Name) == "" {
		return errors.New("workspace name cannot be empty")
	}

	return nil
}

// validateGID validates that a GID is not empty and properly formatted.
func (s *WorkspaceService) validateGID(gid string) error {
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

// ListProjects retrieves projects in a workspace.
func (s *WorkspaceService) ListProjects(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.ProjectCompact, string, error) {
	if err := s.validateGID(workspaceGID); err != nil {
		return nil, "", fmt.Errorf("invalid workspace GID: %w", err)
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	return s.workspaceRepo.ListProjects(ctx, workspaceGID, cursor, limit)
}

// ListUsers retrieves users in a workspace.
func (s *WorkspaceService) ListUsers(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.UserCompact, string, error) {
	if err := s.validateGID(workspaceGID); err != nil {
		return nil, "", fmt.Errorf("invalid workspace GID: %w", err)
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	return s.workspaceRepo.ListUsers(ctx, workspaceGID, cursor, limit)
}

// AddUser adds a user to a workspace.
func (s *WorkspaceService) AddUser(ctx context.Context, workspaceGID, userGID string) error {
	if err := s.validateGID(workspaceGID); err != nil {
		return fmt.Errorf("invalid workspace GID: %w", err)
	}
	if err := s.validateGID(userGID); err != nil {
		return fmt.Errorf("invalid user GID: %w", err)
	}

	return s.workspaceRepo.AddUser(ctx, workspaceGID, userGID)
}

// RemoveUser removes a user from a workspace.
func (s *WorkspaceService) RemoveUser(ctx context.Context, workspaceGID, userGID string) error {
	if err := s.validateGID(workspaceGID); err != nil {
		return fmt.Errorf("invalid workspace GID: %w", err)
	}
	if err := s.validateGID(userGID); err != nil {
		return fmt.Errorf("invalid user GID: %w", err)
	}

	return s.workspaceRepo.RemoveUser(ctx, workspaceGID, userGID)
}

// ListCustomFields retrieves custom fields in a workspace.
func (s *WorkspaceService) ListCustomFields(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.CustomFieldCompact, string, error) {
	if err := s.validateGID(workspaceGID); err != nil {
		return nil, "", fmt.Errorf("invalid workspace GID: %w", err)
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	return s.workspaceRepo.ListCustomFields(ctx, workspaceGID, cursor, limit)
}