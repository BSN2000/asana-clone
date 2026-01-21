// Package repository provides data access layer for the application.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"asana-api/internal/models"
)

// TagPostgresRepository implements TagRepository using PostgreSQL.
type TagPostgresRepository struct {
	db *sql.DB
}

// NewTagPostgresRepository creates a new PostgreSQL-based tag repository.
func NewTagPostgresRepository(db *sql.DB) TagRepository {
	return &TagPostgresRepository{
		db: db,
	}
}

// Create inserts a new tag into the database.
func (r *TagPostgresRepository) Create(ctx context.Context, tag *models.TagResponse) error {
	query := `
		INSERT INTO tags (gid, resource_type, name, workspace_gid, color, notes)
		VALUES ($1, $2, $3, $4, $5, $6)`

	workspaceGID := ""
	if tag.Workspace != nil {
		workspaceGID = tag.Workspace.GID
	}

	_, err := r.db.ExecContext(ctx, query,
		tag.GID, tag.ResourceType, tag.Name, workspaceGID, tag.Color, tag.Notes,
	)

	if err != nil {
		return fmt.Errorf("failed to create tag: %w", err)
	}

	// Handle followers relationship
	if len(tag.Followers) > 0 {
		if err := r.insertTagFollowers(ctx, tag.GID, tag.Followers); err != nil {
			return fmt.Errorf("failed to create tag followers: %w", err)
		}
	}

	return nil
}

// GetByID retrieves a tag by its globally unique identifier.
func (r *TagPostgresRepository) GetByID(ctx context.Context, gid string) (*models.TagResponse, error) {
	query := `
		SELECT t.gid, t.resource_type, t.name, t.color, t.created_at, t.modified_at, t.notes,
		       w.gid, w.resource_type, w.name
		FROM tags t
		LEFT JOIN workspaces w ON t.workspace_gid = w.gid
		WHERE t.gid = $1`

	tag := &models.TagResponse{}
	workspace := models.WorkspaceCompact{}

	err := r.db.QueryRowContext(ctx, query, gid).Scan(
		&tag.GID, &tag.ResourceType, &tag.Name, &tag.Color,
		&tag.CreatedAt, &tag.ModifiedAt, &tag.Notes,
		&workspace.GID, &workspace.ResourceType, &workspace.Name,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("tag with gid %s not found: %w", gid, err)
		}
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}

	// Populate workspace
	if workspace.GID != "" {
		tag.Workspace = &workspace
	}

	// Load followers
	followers, err := r.getTagFollowers(ctx, gid)
	if err != nil {
		return nil, fmt.Errorf("failed to load tag followers: %w", err)
	}
	tag.Followers = followers

	return tag, nil
}

// List retrieves a paginated list of tags for a workspace.
func (r *TagPostgresRepository) List(ctx context.Context, workspaceGID string, cursor string, limit int) ([]*models.TagResponse, string, error) {
	query := `
		SELECT t.gid, t.resource_type, t.name, t.color, t.created_at, t.modified_at, t.notes,
		       w.gid, w.resource_type, w.name
		FROM tags t
		LEFT JOIN workspaces w ON t.workspace_gid = w.gid
		WHERE t.workspace_gid = $1 AND t.gid > $2
		ORDER BY t.gid
		LIMIT $3`

	args := []interface{}{workspaceGID, cursor, limit}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list tags: %w", err)
	}
	defer rows.Close()

	var tags []*models.TagResponse
	var lastGID string

	for rows.Next() {
		tag := &models.TagResponse{}
		workspace := models.WorkspaceCompact{}

		err := rows.Scan(
			&tag.GID, &tag.ResourceType, &tag.Name, &tag.Color,
			&tag.CreatedAt, &tag.ModifiedAt, &tag.Notes,
			&workspace.GID, &workspace.ResourceType, &workspace.Name,
		)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan tag: %w", err)
		}

		// Populate workspace
		if workspace.GID != "" {
			tag.Workspace = &workspace
		}

		// Load followers for this tag
		followers, err := r.getTagFollowers(ctx, tag.GID)
		if err != nil {
			return nil, "", fmt.Errorf("failed to load tag followers: %w", err)
		}
		tag.Followers = followers

		tags = append(tags, tag)
		lastGID = tag.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating tags: %w", err)
	}

	// Set next cursor
	nextCursor := ""
	if len(tags) == limit {
		nextCursor = lastGID
	}

	return tags, nextCursor, nil
}

// Update modifies an existing tag in the database.
func (r *TagPostgresRepository) Update(ctx context.Context, tag *models.TagResponse) error {
	query := `
		UPDATE tags SET
			resource_type = $2, name = $3, workspace_gid = $4, color = $5, notes = $6, modified_at = NOW()
		WHERE gid = $1`

	workspaceGID := ""
	if tag.Workspace != nil {
		workspaceGID = tag.Workspace.GID
	}

	result, err := r.db.ExecContext(ctx, query,
		tag.GID, tag.ResourceType, tag.Name, workspaceGID, tag.Color, tag.Notes,
	)

	if err != nil {
		return fmt.Errorf("failed to update tag: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("tag with gid %s not found", tag.GID)
	}

	// Update followers relationship
	if err := r.updateTagFollowers(ctx, tag); err != nil {
		return fmt.Errorf("failed to update tag followers: %w", err)
	}

	return nil
}

// Delete removes a tag from the database by its globally unique identifier.
func (r *TagPostgresRepository) Delete(ctx context.Context, gid string) error {
	// Delete relationships first
	if err := r.deleteTagRelationships(ctx, gid); err != nil {
		return fmt.Errorf("failed to delete tag relationships: %w", err)
	}

	query := `DELETE FROM tags WHERE gid = $1`

	result, err := r.db.ExecContext(ctx, query, gid)
	if err != nil {
		return fmt.Errorf("failed to delete tag: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("tag with gid %s not found", gid)
	}

	return nil
}

// Helper methods for followers relationship

func (r *TagPostgresRepository) insertTagFollowers(ctx context.Context, tagGID string, followers []*models.UserCompact) error {
	if len(followers) == 0 {
		return nil
	}

	query := `
		INSERT INTO tag_followers (tag_gid, user_gid)
		VALUES ($1, $2)
		ON CONFLICT (tag_gid, user_gid) DO NOTHING`

	for _, follower := range followers {
		if follower == nil {
			continue
		}
		_, err := r.db.ExecContext(ctx, query, tagGID, follower.GID)
		if err != nil {
			return fmt.Errorf("failed to insert tag follower relationship: %w", err)
		}
	}
	return nil
}

func (r *TagPostgresRepository) getTagFollowers(ctx context.Context, tagGID string) ([]*models.UserCompact, error) {
	query := `
		SELECT u.gid, u.resource_type, u.name
		FROM users u
		INNER JOIN tag_followers tf ON u.gid = tf.user_gid
		WHERE tf.tag_gid = $1
		ORDER BY u.name`

	rows, err := r.db.QueryContext(ctx, query, tagGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query tag followers: %w", err)
	}
	defer rows.Close()

	var followers []*models.UserCompact
	for rows.Next() {
		follower := &models.UserCompact{}
		err := rows.Scan(&follower.GID, &follower.ResourceType, &follower.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan follower: %w", err)
		}
		followers = append(followers, follower)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating followers: %w", err)
	}

	return followers, nil
}

func (r *TagPostgresRepository) updateTagFollowers(ctx context.Context, tag *models.TagResponse) error {
	// Delete existing relationships
	if err := r.deleteTagRelationships(ctx, tag.GID); err != nil {
		return err
	}

	// Create new relationships
	if len(tag.Followers) > 0 {
		if err := r.insertTagFollowers(ctx, tag.GID, tag.Followers); err != nil {
			return err
		}
	}

	return nil
}

func (r *TagPostgresRepository) deleteTagRelationships(ctx context.Context, gid string) error {
	queries := []string{
		`DELETE FROM tag_followers WHERE tag_gid = $1`,
	}

	for _, query := range queries {
		if _, err := r.db.ExecContext(ctx, query, gid); err != nil {
			return err
		}
	}

	return nil
}