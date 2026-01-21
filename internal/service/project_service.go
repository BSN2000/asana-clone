// Package service provides business logic for the application.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"asana-api/internal/models"
	"asana-api/internal/repository"
)

// ProjectService provides business logic for project operations.
type ProjectService struct {
	projectRepo repository.ProjectRepository
}

// NewProjectService creates a new project service with dependency injection.
func NewProjectService(projectRepo repository.ProjectRepository) *ProjectService {
	return &ProjectService{
		projectRepo: projectRepo,
	}
}

// CreateProject creates a new project with validation.
func (s *ProjectService) CreateProject(ctx context.Context, project *models.ProjectResponse) error {
	if err := s.validateProjectForCreation(project); err != nil {
		return fmt.Errorf("project validation failed: %w", err)
	}

	// Set default values if not provided
	if project.ResourceType == "" {
		project.ResourceType = "project"
	}

	// Set timestamps
	now := time.Now().UTC()
	if project.CreatedAt.IsZero() {
		project.CreatedAt = now
	}
	if project.ModifiedAt.IsZero() {
		project.ModifiedAt = now
	}

	return s.projectRepo.Create(ctx, project)
}

// GetProjectByID retrieves a project by its globally unique identifier.
func (s *ProjectService) GetProjectByID(ctx context.Context, gid string) (*models.ProjectResponse, error) {
	if err := s.validateGID(gid); err != nil {
		return nil, fmt.Errorf("invalid project GID: %w", err)
	}

	project, err := s.projectRepo.GetByID(ctx, gid)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	return project, nil
}

// ListProjects retrieves a paginated list of projects.
func (s *ProjectService) ListProjects(ctx context.Context, workspaceGID string, archived *bool, cursor string, limit int) ([]*models.ProjectResponse, string, error) {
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

	projects, nextCursor, err := s.projectRepo.List(ctx, workspaceGID, archived, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list projects: %w", err)
	}

	return projects, nextCursor, nil
}

// UpdateProject updates an existing project with validation.
func (s *ProjectService) UpdateProject(ctx context.Context, project *models.ProjectResponse) error {
	if err := s.validateProjectForUpdate(project); err != nil {
		return fmt.Errorf("project validation failed: %w", err)
	}

	return s.projectRepo.Update(ctx, project)
}

// DeleteProject deletes a project by its globally unique identifier.
func (s *ProjectService) DeleteProject(ctx context.Context, gid string) error {
	if err := s.validateGID(gid); err != nil {
		return fmt.Errorf("invalid project GID: %w", err)
	}

	return s.projectRepo.Delete(ctx, gid)
}

// validateProjectForCreation validates a project before creation.
func (s *ProjectService) validateProjectForCreation(project *models.ProjectResponse) error {
	if project == nil {
		return errors.New("project cannot be nil")
	}

	if err := s.validateGID(project.GID); err != nil {
		return fmt.Errorf("invalid project GID: %w", err)
	}

	if strings.TrimSpace(project.Name) == "" {
		return errors.New("project name is required")
	}

	if project.Workspace == nil || strings.TrimSpace(project.Workspace.GID) == "" {
		return errors.New("project workspace is required")
	}

	// Validate workspace GID
	if err := s.validateGID(project.Workspace.GID); err != nil {
		return fmt.Errorf("invalid workspace GID: %w", err)
	}

	return nil
}

// validateProjectForUpdate validates a project before update.
func (s *ProjectService) validateProjectForUpdate(project *models.ProjectResponse) error {
	if project == nil {
		return errors.New("project cannot be nil")
	}

	if err := s.validateGID(project.GID); err != nil {
		return fmt.Errorf("invalid project GID: %w", err)
	}

	// For updates, validate individual fields if provided
	if project.Name != "" && strings.TrimSpace(project.Name) == "" {
		return errors.New("project name cannot be empty")
	}

	if project.Workspace != nil && project.Workspace.GID != "" {
		if err := s.validateGID(project.Workspace.GID); err != nil {
			return fmt.Errorf("invalid workspace GID: %w", err)
		}
	}

	return nil
}

// validateGID validates that a GID is not empty and properly formatted.
func (s *ProjectService) validateGID(gid string) error {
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

// AddTask adds a task to a project.
func (s *ProjectService) AddTask(ctx context.Context, projectGID, taskGID string) error {
	if err := s.validateGID(projectGID); err != nil {
		return fmt.Errorf("invalid project GID: %w", err)
	}
	if err := s.validateGID(taskGID); err != nil {
		return fmt.Errorf("invalid task GID: %w", err)
	}

	return s.projectRepo.AddTask(ctx, projectGID, taskGID)
}

// RemoveTask removes a task from a project.
func (s *ProjectService) RemoveTask(ctx context.Context, projectGID, taskGID string) error {
	if err := s.validateGID(projectGID); err != nil {
		return fmt.Errorf("invalid project GID: %w", err)
	}
	if err := s.validateGID(taskGID); err != nil {
		return fmt.Errorf("invalid task GID: %w", err)
	}

	return s.projectRepo.RemoveTask(ctx, projectGID, taskGID)
}

// ListSections retrieves sections in a project.
func (s *ProjectService) ListSections(ctx context.Context, projectGID, cursor string, limit int) ([]*models.SectionCompact, string, error) {
	if err := s.validateGID(projectGID); err != nil {
		return nil, "", fmt.Errorf("invalid project GID: %w", err)
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	return s.projectRepo.ListSections(ctx, projectGID, cursor, limit)
}

// CreateSection creates a new section in a project.
func (s *ProjectService) CreateSection(ctx context.Context, projectGID string, section *models.SectionCompact) error {
	if err := s.validateGID(projectGID); err != nil {
		return fmt.Errorf("invalid project GID: %w", err)
	}
	if section == nil {
		return errors.New("section cannot be nil")
	}
	if strings.TrimSpace(section.Name) == "" {
		return errors.New("section name is required")
	}

	// Set default values
	if section.ResourceType == "" {
		section.ResourceType = "section"
	}

	return s.projectRepo.CreateSection(ctx, projectGID, section)
}

// ListProjectMemberships retrieves project memberships.
func (s *ProjectService) ListProjectMemberships(ctx context.Context, projectGID, cursor string, limit int) ([]*models.ProjectMembershipCompact, string, error) {
	if err := s.validateGID(projectGID); err != nil {
		return nil, "", fmt.Errorf("invalid project GID: %w", err)
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	return s.projectRepo.ListProjectMemberships(ctx, projectGID, cursor, limit)
}

// ListStatusUpdates retrieves project status updates.
func (s *ProjectService) ListStatusUpdates(ctx context.Context, projectGID, cursor string, limit int) ([]*models.ProjectStatusCompact, string, error) {
	if err := s.validateGID(projectGID); err != nil {
		return nil, "", fmt.Errorf("invalid project GID: %w", err)
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	return s.projectRepo.ListStatusUpdates(ctx, projectGID, cursor, limit)
}