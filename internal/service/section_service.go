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

// SectionService provides business logic for section operations.
type SectionService struct {
	sectionRepo repository.SectionRepository
}

// NewSectionService creates a new section service with dependency injection.
func NewSectionService(sectionRepo repository.SectionRepository) *SectionService {
	return &SectionService{
		sectionRepo: sectionRepo,
	}
}

// CreateSection creates a new section with validation.
func (s *SectionService) CreateSection(ctx context.Context, section *models.SectionResponse) error {
	if err := s.validateSectionForCreation(section); err != nil {
		return fmt.Errorf("section validation failed: %w", err)
	}

	// Set default values if not provided
	if section.ResourceType == "" {
		section.ResourceType = "section"
	}

	return s.sectionRepo.Create(ctx, section)
}

// GetSectionByID retrieves a section by its globally unique identifier.
func (s *SectionService) GetSectionByID(ctx context.Context, gid string) (*models.SectionResponse, error) {
	if err := s.validateGID(gid); err != nil {
		return nil, fmt.Errorf("invalid section GID: %w", err)
	}

	section, err := s.sectionRepo.GetByID(ctx, gid)
	if err != nil {
		return nil, fmt.Errorf("failed to get section: %w", err)
	}

	return section, nil
}

// ListSections retrieves a paginated list of sections for a project.
func (s *SectionService) ListSections(ctx context.Context, projectGID string, cursor string, limit int) ([]*models.SectionResponse, string, error) {
	if err := s.validateGID(projectGID); err != nil {
		return nil, "", fmt.Errorf("invalid project GID: %w", err)
	}

	if limit <= 0 {
		limit = 50 // Default limit
	}
	if limit > 100 {
		limit = 100 // Maximum limit
	}

	sections, nextCursor, err := s.sectionRepo.List(ctx, projectGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list sections: %w", err)
	}

	return sections, nextCursor, nil
}

// UpdateSection updates an existing section with validation.
func (s *SectionService) UpdateSection(ctx context.Context, section *models.SectionResponse) error {
	if err := s.validateSectionForUpdate(section); err != nil {
		return fmt.Errorf("section validation failed: %w", err)
	}

	return s.sectionRepo.Update(ctx, section)
}

// DeleteSection deletes a section by its globally unique identifier.
func (s *SectionService) DeleteSection(ctx context.Context, gid string) error {
	if err := s.validateGID(gid); err != nil {
		return fmt.Errorf("invalid section GID: %w", err)
	}

	return s.sectionRepo.Delete(ctx, gid)
}

// validateSectionForCreation validates a section before creation.
func (s *SectionService) validateSectionForCreation(section *models.SectionResponse) error {
	if section == nil {
		return errors.New("section cannot be nil")
	}

	if err := s.validateGID(section.GID); err != nil {
		return fmt.Errorf("invalid section GID: %w", err)
	}

	if strings.TrimSpace(section.Name) == "" {
		return errors.New("section name is required")
	}

	if section.Project == nil || strings.TrimSpace(section.Project.GID) == "" {
		return errors.New("section project is required")
	}

	// Validate project GID
	if err := s.validateGID(section.Project.GID); err != nil {
		return fmt.Errorf("invalid project GID: %w", err)
	}

	return nil
}

// validateSectionForUpdate validates a section before update.
func (s *SectionService) validateSectionForUpdate(section *models.SectionResponse) error {
	if section == nil {
		return errors.New("section cannot be nil")
	}

	if err := s.validateGID(section.GID); err != nil {
		return fmt.Errorf("invalid section GID: %w", err)
	}

	// For updates, validate individual fields if provided
	if section.Name != "" && strings.TrimSpace(section.Name) == "" {
		return errors.New("section name cannot be empty")
	}

	if section.Project != nil && section.Project.GID != "" {
		if err := s.validateGID(section.Project.GID); err != nil {
			return fmt.Errorf("invalid project GID: %w", err)
		}
	}

	return nil
}

// validateGID validates that a GID is not empty and properly formatted.
func (s *SectionService) validateGID(gid string) error {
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