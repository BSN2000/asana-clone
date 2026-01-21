// Package repository provides data access layer for the application.
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"asana-api/internal/models"
)

// WorkspacePostgresRepository implements WorkspaceRepository using PostgreSQL.
type WorkspacePostgresRepository struct {
	db *sql.DB
}

// NewWorkspacePostgresRepository creates a new PostgreSQL-based workspace repository.
func NewWorkspacePostgresRepository(db *sql.DB) WorkspaceRepository {
	return &WorkspacePostgresRepository{
		db: db,
	}
}

// Create inserts a new workspace into the database.
func (r *WorkspacePostgresRepository) Create(ctx context.Context, workspace *models.WorkspaceResponse) error {
	emailDomainsJSON, err := json.Marshal(workspace.EmailDomains)
	if err != nil {
		return fmt.Errorf("failed to marshal email domains: %w", err)
	}

	query := `
		INSERT INTO workspaces (gid, resource_type, name, is_organization, email_domains)
		VALUES ($1, $2, $3, $4, $5)`

	_, err = r.db.ExecContext(ctx, query,
		workspace.GID, workspace.ResourceType, workspace.Name,
		workspace.IsOrganization, string(emailDomainsJSON),
	)

	if err != nil {
		return fmt.Errorf("failed to create workspace: %w", err)
	}

	return nil
}

// GetByID retrieves a workspace by its globally unique identifier.
func (r *WorkspacePostgresRepository) GetByID(ctx context.Context, gid string) (*models.WorkspaceResponse, error) {
	query := `
		SELECT gid, resource_type, name, is_organization, email_domains, created_at, modified_at
		FROM workspaces
		WHERE gid = $1`

	workspace := &models.WorkspaceResponse{}
	var emailDomainsJSON string

	err := r.db.QueryRowContext(ctx, query, gid).Scan(
		&workspace.GID, &workspace.ResourceType, &workspace.Name,
		&workspace.IsOrganization, &emailDomainsJSON,
		&workspace.CreatedAt, &workspace.ModifiedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("workspace with gid %s not found: %w", gid, err)
		}
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}

	// Unmarshal email domains
	if err := json.Unmarshal([]byte(emailDomainsJSON), &workspace.EmailDomains); err != nil {
		return nil, fmt.Errorf("failed to unmarshal email domains: %w", err)
	}

	return workspace, nil
}

// List retrieves a paginated list of workspaces.
func (r *WorkspacePostgresRepository) List(ctx context.Context, cursor string, limit int) ([]*models.WorkspaceResponse, string, error) {
	query := `
		SELECT gid, resource_type, name, is_organization, email_domains, created_at, modified_at
		FROM workspaces
		WHERE gid > $1
		ORDER BY gid
		LIMIT $2`

	rows, err := r.db.QueryContext(ctx, query, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list workspaces: %w", err)
	}
	defer rows.Close()

	var workspaces []*models.WorkspaceResponse
	var lastGID string

	for rows.Next() {
		workspace := &models.WorkspaceResponse{}
		var emailDomainsJSON string

		err := rows.Scan(
			&workspace.GID, &workspace.ResourceType, &workspace.Name,
			&workspace.IsOrganization, &emailDomainsJSON,
			&workspace.CreatedAt, &workspace.ModifiedAt,
		)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan workspace: %w", err)
		}

		// Unmarshal email domains
		if err := json.Unmarshal([]byte(emailDomainsJSON), &workspace.EmailDomains); err != nil {
			return nil, "", fmt.Errorf("failed to unmarshal email domains: %w", err)
		}

		workspaces = append(workspaces, workspace)
		lastGID = workspace.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating workspaces: %w", err)
	}

	// Set next cursor
	nextCursor := ""
	if len(workspaces) == limit {
		nextCursor = lastGID
	}

	return workspaces, nextCursor, nil
}

// Update modifies an existing workspace in the database.
func (r *WorkspacePostgresRepository) Update(ctx context.Context, workspace *models.WorkspaceResponse) error {
	emailDomainsJSON, err := json.Marshal(workspace.EmailDomains)
	if err != nil {
		return fmt.Errorf("failed to marshal email domains: %w", err)
	}

	query := `
		UPDATE workspaces SET
			resource_type = $2, name = $3, is_organization = $4, email_domains = $5, modified_at = NOW()
		WHERE gid = $1`

	result, err := r.db.ExecContext(ctx, query,
		workspace.GID, workspace.ResourceType, workspace.Name,
		workspace.IsOrganization, string(emailDomainsJSON),
	)

	if err != nil {
		return fmt.Errorf("failed to update workspace: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("workspace with gid %s not found", workspace.GID)
	}

	return nil
}

// Delete removes a workspace from the database by its globally unique identifier.
func (r *WorkspacePostgresRepository) Delete(ctx context.Context, gid string) error {
	query := `DELETE FROM workspaces WHERE gid = $1`

	result, err := r.db.ExecContext(ctx, query, gid)
	if err != nil {
		return fmt.Errorf("failed to delete workspace: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("workspace with gid %s not found", gid)
	}

	return nil
}

// ListProjects retrieves projects in a workspace with pagination.
func (r *WorkspacePostgresRepository) ListProjects(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.ProjectCompact, string, error) {
	query := `
		SELECT gid, resource_type, name
		FROM projects
		WHERE workspace_gid = $1 AND gid > $2
		ORDER BY gid
		LIMIT $3`

	rows, err := r.db.QueryContext(ctx, query, workspaceGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list projects in workspace: %w", err)
	}
	defer rows.Close()

	var projects []*models.ProjectCompact
	var lastGID string

	for rows.Next() {
		project := &models.ProjectCompact{}
		err := rows.Scan(&project.GID, &project.ResourceType, &project.Name)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan project: %w", err)
		}
		projects = append(projects, project)
		lastGID = project.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating projects: %w", err)
	}

	nextCursor := ""
	if len(projects) == limit {
		nextCursor = lastGID
	}

	return projects, nextCursor, nil
}

// ListUsers retrieves users in a workspace with pagination.
func (r *WorkspacePostgresRepository) ListUsers(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.UserCompact, string, error) {
	query := `
		SELECT u.gid, u.resource_type, u.name
		FROM users u
		INNER JOIN workspace_users wu ON u.gid = wu.user_gid
		WHERE wu.workspace_gid = $1 AND u.gid > $2
		ORDER BY u.gid
		LIMIT $3`

	rows, err := r.db.QueryContext(ctx, query, workspaceGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list users in workspace: %w", err)
	}
	defer rows.Close()

	var users []*models.UserCompact
	var lastGID string

	for rows.Next() {
		user := &models.UserCompact{}
		err := rows.Scan(&user.GID, &user.ResourceType, &user.Name)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
		lastGID = user.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating users: %w", err)
	}

	nextCursor := ""
	if len(users) == limit {
		nextCursor = lastGID
	}

	return users, nextCursor, nil
}

// AddUser adds a user to a workspace.
func (r *WorkspacePostgresRepository) AddUser(ctx context.Context, workspaceGID, userGID string) error {
	query := `
		INSERT INTO workspace_users (workspace_gid, user_gid)
		VALUES ($1, $2)
		ON CONFLICT (workspace_gid, user_gid) DO NOTHING`

	_, err := r.db.ExecContext(ctx, query, workspaceGID, userGID)
	if err != nil {
		return fmt.Errorf("failed to add user to workspace: %w", err)
	}

	return nil
}

// RemoveUser removes a user from a workspace.
func (r *WorkspacePostgresRepository) RemoveUser(ctx context.Context, workspaceGID, userGID string) error {
	query := `DELETE FROM workspace_users WHERE workspace_gid = $1 AND user_gid = $2`

	result, err := r.db.ExecContext(ctx, query, workspaceGID, userGID)
	if err != nil {
		return fmt.Errorf("failed to remove user from workspace: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user %s not found in workspace %s", userGID, workspaceGID)
	}

	return nil
}

// ListCustomFields retrieves custom fields in a workspace with pagination.
func (r *WorkspacePostgresRepository) ListCustomFields(ctx context.Context, workspaceGID, cursor string, limit int) ([]*models.CustomFieldCompact, string, error) {
	query := `
		SELECT gid, resource_type, name, type
		FROM custom_fields
		WHERE workspace_gid = $1 AND gid > $2
		ORDER BY gid
		LIMIT $3`

	rows, err := r.db.QueryContext(ctx, query, workspaceGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list custom fields in workspace: %w", err)
	}
	defer rows.Close()

	var customFields []*models.CustomFieldCompact
	var lastGID string

	for rows.Next() {
		cf := &models.CustomFieldCompact{}
		err := rows.Scan(&cf.GID, &cf.ResourceType, &cf.Name, &cf.Type)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan custom field: %w", err)
		}
		customFields = append(customFields, cf)
		lastGID = cf.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating custom fields: %w", err)
	}

	nextCursor := ""
	if len(customFields) == limit {
		nextCursor = lastGID
	}

	return customFields, nextCursor, nil
}