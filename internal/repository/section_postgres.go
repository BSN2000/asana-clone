// Package repository provides data access layer for the application.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"asana-api/internal/models"
)

// SectionPostgresRepository implements SectionRepository using PostgreSQL.
type SectionPostgresRepository struct {
	db *sql.DB
}

// NewSectionPostgresRepository creates a new PostgreSQL-based section repository.
func NewSectionPostgresRepository(db *sql.DB) SectionRepository {
	return &SectionPostgresRepository{
		db: db,
	}
}

// Create inserts a new section into the database.
func (r *SectionPostgresRepository) Create(ctx context.Context, section *models.SectionResponse) error {
	query := `
		INSERT INTO sections (gid, resource_type, name, project_gid)
		VALUES ($1, $2, $3, $4)`

	projectGID := ""
	if section.Project != nil {
		projectGID = section.Project.GID
	}

	_, err := r.db.ExecContext(ctx, query,
		section.GID, section.ResourceType, section.Name, projectGID,
	)

	if err != nil {
		return fmt.Errorf("failed to create section: %w", err)
	}

	return nil
}

// GetByID retrieves a section by its globally unique identifier.
func (r *SectionPostgresRepository) GetByID(ctx context.Context, gid string) (*models.SectionResponse, error) {
	query := `
		SELECT s.gid, s.resource_type, s.name, s.created_at, s.modified_at,
		       p.gid, p.resource_type, p.name
		FROM sections s
		LEFT JOIN projects p ON s.project_gid = p.gid
		WHERE s.gid = $1`

	section := &models.SectionResponse{}
	project := models.ProjectCompact{}

	err := r.db.QueryRowContext(ctx, query, gid).Scan(
		&section.GID, &section.ResourceType, &section.Name,
		&section.CreatedAt, &section.ModifiedAt,
		&project.GID, &project.ResourceType, &project.Name,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("section with gid %s not found: %w", gid, err)
		}
		return nil, fmt.Errorf("failed to get section: %w", err)
	}

	// Populate project if exists
	if project.GID != "" {
		section.Project = &project
	}

	return section, nil
}

// List retrieves a paginated list of sections for a project.
func (r *SectionPostgresRepository) List(ctx context.Context, projectGID string, cursor string, limit int) ([]*models.SectionResponse, string, error) {
	query := `
		SELECT s.gid, s.resource_type, s.name, s.created_at, s.modified_at,
		       p.gid, p.resource_type, p.name
		FROM sections s
		LEFT JOIN projects p ON s.project_gid = p.gid
		WHERE s.project_gid = $1 AND s.gid > $2
		ORDER BY s.gid
		LIMIT $3`

	args := []interface{}{projectGID, cursor, limit}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list sections: %w", err)
	}
	defer rows.Close()

	var sections []*models.SectionResponse
	var lastGID string

	for rows.Next() {
		section := &models.SectionResponse{}
		project := models.ProjectCompact{}

		err := rows.Scan(
			&section.GID, &section.ResourceType, &section.Name,
			&section.CreatedAt, &section.ModifiedAt,
			&project.GID, &project.ResourceType, &project.Name,
		)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan section: %w", err)
		}

		// Populate project
		if project.GID != "" {
			section.Project = &project
		}

		sections = append(sections, section)
		lastGID = section.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating sections: %w", err)
	}

	// Set next cursor
	nextCursor := ""
	if len(sections) == limit {
		nextCursor = lastGID
	}

	return sections, nextCursor, nil
}

// Update modifies an existing section in the database.
func (r *SectionPostgresRepository) Update(ctx context.Context, section *models.SectionResponse) error {
	query := `
		UPDATE sections SET
			resource_type = $2, name = $3, project_gid = $4, modified_at = NOW()
		WHERE gid = $1`

	projectGID := ""
	if section.Project != nil {
		projectGID = section.Project.GID
	}

	result, err := r.db.ExecContext(ctx, query,
		section.GID, section.ResourceType, section.Name, projectGID,
	)

	if err != nil {
		return fmt.Errorf("failed to update section: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("section with gid %s not found", section.GID)
	}

	return nil
}

// Delete removes a section from the database by its globally unique identifier.
func (r *SectionPostgresRepository) Delete(ctx context.Context, gid string) error {
	query := `DELETE FROM sections WHERE gid = $1`

	result, err := r.db.ExecContext(ctx, query, gid)
	if err != nil {
		return fmt.Errorf("failed to delete section: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("section with gid %s not found", gid)
	}

	return nil
}