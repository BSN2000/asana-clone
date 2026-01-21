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

// TagService provides business logic for tag operations.
type TagService struct {
	tagRepo repository.TagRepository
}

// NewTagService creates a new tag service with dependency injection.
func NewTagService(tagRepo repository.TagRepository) *TagService {
	return &TagService{
		tagRepo: tagRepo,
	}
}

// CreateTag creates a new tag with validation.
func (s *TagService) CreateTag(ctx context.Context, tag *models.TagResponse) error {
	if err := s.validateTagForCreation(tag); err != nil {
		return fmt.Errorf("tag validation failed: %w", err)
	}

	// Set default values if not provided
	if tag.ResourceType == "" {
		tag.ResourceType = "tag"
	}

	// Set timestamps
	now := time.Now().UTC()
	if tag.CreatedAt.IsZero() {
		tag.CreatedAt = now
	}
	if tag.ModifiedAt.IsZero() {
		tag.ModifiedAt = now
	}

	return s.tagRepo.Create(ctx, tag)
}

// GetTagByID retrieves a tag by its globally unique identifier.
func (s *TagService) GetTagByID(ctx context.Context, gid string) (*models.TagResponse, error) {
	if err := s.validateGID(gid); err != nil {
		return nil, fmt.Errorf("invalid tag GID: %w", err)
	}

	tag, err := s.tagRepo.GetByID(ctx, gid)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}

	return tag, nil
}

// ListTags retrieves a paginated list of tags for a workspace.
func (s *TagService) ListTags(ctx context.Context, workspaceGID string, cursor string, limit int) ([]*models.TagResponse, string, error) {
	if err := s.validateGID(workspaceGID); err != nil {
		return nil, "", fmt.Errorf("invalid workspace GID: %w", err)
	}

	if limit <= 0 {
		limit = 50 // Default limit
	}
	if limit > 100 {
		limit = 100 // Maximum limit
	}

	tags, nextCursor, err := s.tagRepo.List(ctx, workspaceGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list tags: %w", err)
	}

	return tags, nextCursor, nil
}

// UpdateTag updates an existing tag with validation.
func (s *TagService) UpdateTag(ctx context.Context, tag *models.TagResponse) error {
	if err := s.validateTagForUpdate(tag); err != nil {
		return fmt.Errorf("tag validation failed: %w", err)
	}

	return s.tagRepo.Update(ctx, tag)
}

// DeleteTag deletes a tag by its globally unique identifier.
func (s *TagService) DeleteTag(ctx context.Context, gid string) error {
	if err := s.validateGID(gid); err != nil {
		return fmt.Errorf("invalid tag GID: %w", err)
	}

	return s.tagRepo.Delete(ctx, gid)
}

// validateTagForCreation validates a tag before creation.
func (s *TagService) validateTagForCreation(tag *models.TagResponse) error {
	if tag == nil {
		return errors.New("tag cannot be nil")
	}

	if err := s.validateGID(tag.GID); err != nil {
		return fmt.Errorf("invalid tag GID: %w", err)
	}

	if strings.TrimSpace(tag.Name) == "" {
		return errors.New("tag name is required")
	}

	if tag.Workspace == nil || strings.TrimSpace(tag.Workspace.GID) == "" {
		return errors.New("tag workspace is required")
	}

	// Validate workspace GID
	if err := s.validateGID(tag.Workspace.GID); err != nil {
		return fmt.Errorf("invalid workspace GID: %w", err)
	}

	return nil
}

// validateTagForUpdate validates a tag before update.
func (s *TagService) validateTagForUpdate(tag *models.TagResponse) error {
	if tag == nil {
		return errors.New("tag cannot be nil")
	}

	if err := s.validateGID(tag.GID); err != nil {
		return fmt.Errorf("invalid tag GID: %w", err)
	}

	// For updates, validate individual fields if provided
	if tag.Name != "" && strings.TrimSpace(tag.Name) == "" {
		return errors.New("tag name cannot be empty")
	}

	if tag.Workspace != nil && tag.Workspace.GID != "" {
		if err := s.validateGID(tag.Workspace.GID); err != nil {
			return fmt.Errorf("invalid workspace GID: %w", err)
		}
	}

	return nil
}

// validateGID validates that a GID is not empty and properly formatted.
func (s *TagService) validateGID(gid string) error {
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