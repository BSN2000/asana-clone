// Package repository provides data access layer for the application.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"asana-api/internal/models"
)

// UserPostgresRepository implements UserRepository using PostgreSQL.
type UserPostgresRepository struct {
	db *sql.DB
}

// NewUserPostgresRepository creates a new PostgreSQL-based user repository.
func NewUserPostgresRepository(db *sql.DB) UserRepository {
	return &UserPostgresRepository{
		db: db,
	}
}

// Create inserts a new user into the database.
func (r *UserPostgresRepository) Create(ctx context.Context, user *models.UserResponse) error {
	query := `
		INSERT INTO users (gid, resource_type, name, email)
		VALUES ($1, $2, $3, $4)`

	_, err := r.db.ExecContext(ctx, query,
		user.GID, user.ResourceType, user.Name, user.Email,
	)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// GetByID retrieves a user by their globally unique identifier.
func (r *UserPostgresRepository) GetByID(ctx context.Context, gid string) (*models.UserResponse, error) {
	query := `
		SELECT gid, resource_type, name, email
		FROM users
		WHERE gid = $1`

	user := &models.UserResponse{}
	err := r.db.QueryRowContext(ctx, query, gid).Scan(
		&user.GID, &user.ResourceType, &user.Name, &user.Email,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user with gid %s not found: %w", gid, err)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Load workspaces for this user
	workspaces, err := r.getUserWorkspaces(ctx, gid)
	if err != nil {
		return nil, fmt.Errorf("failed to load user workspaces: %w", err)
	}
	user.Workspaces = workspaces

	return user, nil
}

// GetByEmail retrieves a user by their email address.
func (r *UserPostgresRepository) GetByEmail(ctx context.Context, email string) (*models.UserResponse, error) {
	query := `
		SELECT gid, resource_type, name, email
		FROM users
		WHERE email = $1`

	user := &models.UserResponse{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.GID, &user.ResourceType, &user.Name, &user.Email,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user with email %s not found: %w", email, err)
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	// Load workspaces for this user
	workspaces, err := r.getUserWorkspaces(ctx, user.GID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user workspaces: %w", err)
	}
	user.Workspaces = workspaces

	return user, nil
}

// List retrieves a paginated list of users.
func (r *UserPostgresRepository) List(ctx context.Context, workspaceGID string, cursor string, limit int) ([]*models.UserResponse, string, error) {
	var query string
	var args []interface{}

	if workspaceGID != "" {
		// List users in a specific workspace
		query = `
			SELECT u.gid, u.resource_type, u.name, u.email
			FROM users u
			INNER JOIN team_memberships tm ON u.gid = tm.user_gid
			INNER JOIN teams t ON tm.team_gid = t.gid
			WHERE t.workspace_gid = $1 AND u.gid > $2
			ORDER BY u.gid
			LIMIT $3`
		args = []interface{}{workspaceGID, cursor, limit}
	} else {
		// List all users
		query = `
			SELECT gid, resource_type, name, email
			FROM users
			WHERE gid > $1
			ORDER BY gid
			LIMIT $2`
		args = []interface{}{cursor, limit}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*models.UserResponse
	var lastGID string

	for rows.Next() {
		user := &models.UserResponse{}
		err := rows.Scan(&user.GID, &user.ResourceType, &user.Name, &user.Email)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan user: %w", err)
		}

		// Load workspaces for this user
		workspaces, err := r.getUserWorkspaces(ctx, user.GID)
		if err != nil {
			return nil, "", fmt.Errorf("failed to load user workspaces: %w", err)
		}
		user.Workspaces = workspaces

		users = append(users, user)
		lastGID = user.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating users: %w", err)
	}

	// Set next cursor
	nextCursor := ""
	if len(users) == limit {
		nextCursor = lastGID
	}

	return users, nextCursor, nil
}

// Update modifies an existing user in the database.
func (r *UserPostgresRepository) Update(ctx context.Context, user *models.UserResponse) error {
	query := `
		UPDATE users SET
			resource_type = $2, name = $3, email = $4
		WHERE gid = $1`

	result, err := r.db.ExecContext(ctx, query,
		user.GID, user.ResourceType, user.Name, user.Email,
	)

	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user with gid %s not found", user.GID)
	}

	return nil
}

// Delete removes a user from the database by their globally unique identifier.
func (r *UserPostgresRepository) Delete(ctx context.Context, gid string) error {
	query := `DELETE FROM users WHERE gid = $1`

	result, err := r.db.ExecContext(ctx, query, gid)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user with gid %s not found", gid)
	}

	return nil
}

// getUserWorkspaces retrieves workspaces that a user has access to.
func (r *UserPostgresRepository) getUserWorkspaces(ctx context.Context, userGID string) ([]models.WorkspaceCompact, error) {
	query := `
		SELECT DISTINCT w.gid, w.resource_type, w.name
		FROM workspaces w
		INNER JOIN teams t ON w.gid = t.workspace_gid
		INNER JOIN team_memberships tm ON t.gid = tm.team_gid
		WHERE tm.user_gid = $1`

	rows, err := r.db.QueryContext(ctx, query, userGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query user workspaces: %w", err)
	}
	defer rows.Close()

	var workspaces []models.WorkspaceCompact
	for rows.Next() {
		var workspace models.WorkspaceCompact
		err := rows.Scan(&workspace.GID, &workspace.ResourceType, &workspace.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan workspace: %w", err)
		}
		workspaces = append(workspaces, workspace)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating workspaces: %w", err)
	}

	return workspaces, nil
}