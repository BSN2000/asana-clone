// Package repository provides data access layer for the application.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"asana-api/internal/models"
)

// ProjectPostgresRepository implements ProjectRepository using PostgreSQL.
type ProjectPostgresRepository struct {
	db *sql.DB
}

// NewProjectPostgresRepository creates a new PostgreSQL-based project repository.
func NewProjectPostgresRepository(db *sql.DB) ProjectRepository {
	return &ProjectPostgresRepository{
		db: db,
	}
}

// Create inserts a new project into the database.
func (r *ProjectPostgresRepository) Create(ctx context.Context, project *models.ProjectResponse) error {
	query := `
		INSERT INTO projects (
			gid, resource_type, name, workspace_gid, owner_gid,
			archived, public, notes, html_notes, color,
			due_date, start_on, created_at, modified_at,
			layout, default_view, icon, permalink_url
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14,
			$15, $16, $17, $18
		)`

	// Use NULL for owner_gid if no owner is specified
	var ownerGID interface{}
	if project.Owner != nil && project.Owner.GID != "" {
		ownerGID = project.Owner.GID
	} else {
		ownerGID = nil
	}

	_, err := r.db.ExecContext(ctx, query,
		project.GID, project.ResourceType, project.Name, project.Workspace.GID, ownerGID,
		project.Archived, project.Public, project.Notes, project.HTMLNotes, project.Color,
		project.DueDate, project.StartOn, project.CreatedAt, project.ModifiedAt,
		project.Layout, project.DefaultView, project.Icon, project.PermalinkURL,
	)

	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	// Handle many-to-many relationships
	if len(project.Followers) > 0 {
		if err := r.insertProjectFollowers(ctx, project.GID, project.Followers); err != nil {
			return fmt.Errorf("failed to create project followers: %w", err)
		}
	}

	if len(project.Tags) > 0 {
		if err := r.insertProjectTags(ctx, project.GID, project.Tags); err != nil {
			return fmt.Errorf("failed to create project tags: %w", err)
		}
	}

	return nil
}

// GetByID retrieves a project by its globally unique identifier.
func (r *ProjectPostgresRepository) GetByID(ctx context.Context, gid string) (*models.ProjectResponse, error) {
	query := `
		SELECT
			p.gid, p.resource_type, p.name, p.workspace_gid, p.owner_gid,
			p.archived, p.public, p.notes, p.html_notes, p.color,
			p.due_date, p.start_on, p.created_at, p.modified_at,
			p.layout, p.default_view, p.icon, p.permalink_url,
			w.gid, w.resource_type, w.name
		FROM projects p
		LEFT JOIN workspaces w ON p.workspace_gid = w.gid
		WHERE p.gid = $1`

	project := &models.ProjectResponse{}
	workspace := models.WorkspaceCompact{}
	var (
		ownerGID, workspaceGID                                                    sql.NullString
		notes, htmlNotes, color, layout, defaultView, icon, permalinkURL          sql.NullString
		dueDate, startOn                                                          sql.NullTime
	)

	err := r.db.QueryRowContext(ctx, query, gid).Scan(
		&project.GID, &project.ResourceType, &project.Name, &workspaceGID, &ownerGID,
		&project.Archived, &project.Public, &notes, &htmlNotes, &color,
		&dueDate, &startOn, &project.CreatedAt, &project.ModifiedAt,
		&layout, &defaultView, &icon, &permalinkURL,
		&workspace.GID, &workspace.ResourceType, &workspace.Name,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("project with gid %s not found: %w", gid, err)
		}
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	// Populate nullable string fields
	project.Notes = notes.String
	project.HTMLNotes = htmlNotes.String
	project.Color = color.String
	project.Layout = layout.String
	project.DefaultView = defaultView.String
	project.Icon = icon.String
	project.PermalinkURL = permalinkURL.String

	// Populate nullable time fields
	project.DueDate = nullTimeToTimePtr(dueDate)
	project.StartOn = nullTimeToTimePtr(startOn)

	// Populate workspace
	project.Workspace = &workspace

	// Populate owner if exists
	if ownerGID.Valid {
		project.Owner = &models.UserCompact{GID: ownerGID.String}
	}

	// Load relationships
	if followers, err := r.getProjectFollowers(ctx, gid); err != nil {
		return nil, fmt.Errorf("failed to load project followers: %w", err)
	} else {
		project.Followers = followers
	}

	if tags, err := r.getProjectTags(ctx, gid); err != nil {
		return nil, fmt.Errorf("failed to load project tags: %w", err)
	} else {
		project.Tags = tags
	}

	return project, nil
}

// List retrieves a paginated list of projects.
func (r *ProjectPostgresRepository) List(ctx context.Context, workspaceGID string, archived *bool, cursor string, limit int) ([]*models.ProjectResponse, string, error) {
	var query string
	var args []interface{}
	argIndex := 1

	query = `
		SELECT
			p.gid, p.resource_type, p.name, p.workspace_gid, p.owner_gid,
			p.archived, p.public, p.notes, p.html_notes, p.color,
			p.due_date, p.start_on, p.created_at, p.modified_at,
			p.layout, p.default_view, p.icon, p.permalink_url,
			w.gid, w.resource_type, w.name
		FROM projects p
		LEFT JOIN workspaces w ON p.workspace_gid = w.gid
		WHERE p.gid > $1`

	args = append(args, cursor)
	argIndex++

	if workspaceGID != "" {
		query += fmt.Sprintf(" AND p.workspace_gid = $%d", argIndex)
		args = append(args, workspaceGID)
		argIndex++
	}

	if archived != nil {
		query += fmt.Sprintf(" AND p.archived = $%d", argIndex)
		args = append(args, *archived)
		argIndex++
	}

	query += fmt.Sprintf(" ORDER BY p.gid LIMIT $%d", argIndex)
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list projects: %w", err)
	}
	defer rows.Close()

	var projects []*models.ProjectResponse
	var lastGID string

	for rows.Next() {
		project := &models.ProjectResponse{}
		workspace := models.WorkspaceCompact{}
		var (
			ownerGID, workspaceGID                                                    sql.NullString
			notes, htmlNotes, color, layout, defaultView, icon, permalinkURL          sql.NullString
			dueDate, startOn                                                          sql.NullTime
		)

		err := rows.Scan(
			&project.GID, &project.ResourceType, &project.Name, &workspaceGID, &ownerGID,
			&project.Archived, &project.Public, &notes, &htmlNotes, &color,
			&dueDate, &startOn, &project.CreatedAt, &project.ModifiedAt,
			&layout, &defaultView, &icon, &permalinkURL,
			&workspace.GID, &workspace.ResourceType, &workspace.Name,
		)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan project: %w", err)
		}

		// Populate nullable string fields
		project.Notes = notes.String
		project.HTMLNotes = htmlNotes.String
		project.Color = color.String
		project.Layout = layout.String
		project.DefaultView = defaultView.String
		project.Icon = icon.String
		project.PermalinkURL = permalinkURL.String

		// Populate nullable time fields
		project.DueDate = nullTimeToTimePtr(dueDate)
		project.StartOn = nullTimeToTimePtr(startOn)

		// Populate workspace
		project.Workspace = &workspace

		// Populate owner if exists
		if ownerGID.Valid {
			project.Owner = &models.UserCompact{GID: ownerGID.String}
		}

		projects = append(projects, project)
		lastGID = project.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating projects: %w", err)
	}

	// Set next cursor
	nextCursor := ""
	if len(projects) == limit {
		nextCursor = lastGID
	}

	return projects, nextCursor, nil
}

// Update modifies an existing project in the database.
func (r *ProjectPostgresRepository) Update(ctx context.Context, project *models.ProjectResponse) error {
	query := `
		UPDATE projects SET
			resource_type = $2, name = $3, workspace_gid = $4, owner_gid = $5,
			archived = $6, public = $7, notes = $8, html_notes = $9, color = $10,
			due_date = $11, start_on = $12, modified_at = $13,
			layout = $14, default_view = $15, icon = $16, permalink_url = $17
		WHERE gid = $1`

	// Use NULL for owner_gid if no owner is specified
	var ownerGID interface{}
	if project.Owner != nil && project.Owner.GID != "" {
		ownerGID = project.Owner.GID
	} else {
		ownerGID = nil
	}

	result, err := r.db.ExecContext(ctx, query,
		project.GID, project.ResourceType, project.Name, project.Workspace.GID, ownerGID,
		project.Archived, project.Public, project.Notes, project.HTMLNotes, project.Color,
		project.DueDate, project.StartOn, project.ModifiedAt,
		project.Layout, project.DefaultView, project.Icon, project.PermalinkURL,
	)

	if err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("project with gid %s not found", project.GID)
	}

	// Update relationships
	if err := r.updateProjectRelationships(ctx, project); err != nil {
		return fmt.Errorf("failed to update project relationships: %w", err)
	}

	return nil
}

// Delete removes a project from the database by its globally unique identifier.
func (r *ProjectPostgresRepository) Delete(ctx context.Context, gid string) error {
	// Delete relationships first
	if err := r.deleteProjectRelationships(ctx, gid); err != nil {
		return fmt.Errorf("failed to delete project relationships: %w", err)
	}

	query := `DELETE FROM projects WHERE gid = $1`

	result, err := r.db.ExecContext(ctx, query, gid)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("project with gid %s not found", gid)
	}

	return nil
}

// Relationship management methods

func (r *ProjectPostgresRepository) insertProjectFollowers(ctx context.Context, projectGID string, followers []*models.UserCompact) error {
	if len(followers) == 0 {
		return nil
	}

	query := `
		INSERT INTO project_followers (project_gid, user_gid)
		VALUES ($1, $2)
		ON CONFLICT (project_gid, user_gid) DO NOTHING`

	for _, follower := range followers {
		if follower == nil {
			continue
		}
		_, err := r.db.ExecContext(ctx, query, projectGID, follower.GID)
		if err != nil {
			return fmt.Errorf("failed to insert project follower relationship: %w", err)
		}
	}
	return nil
}

func (r *ProjectPostgresRepository) getProjectFollowers(ctx context.Context, projectGID string) ([]*models.UserCompact, error) {
	query := `
		SELECT u.gid, u.resource_type, u.name
		FROM users u
		INNER JOIN project_followers pf ON u.gid = pf.user_gid
		WHERE pf.project_gid = $1
		ORDER BY u.name`

	rows, err := r.db.QueryContext(ctx, query, projectGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query project followers: %w", err)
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

func (r *ProjectPostgresRepository) insertProjectTags(ctx context.Context, projectGID string, tags []*models.TagCompact) error {
	if len(tags) == 0 {
		return nil
	}

	query := `
		INSERT INTO project_tags (project_gid, tag_gid)
		VALUES ($1, $2)
		ON CONFLICT (project_gid, tag_gid) DO NOTHING`

	for _, tag := range tags {
		if tag == nil {
			continue
		}
		_, err := r.db.ExecContext(ctx, query, projectGID, tag.GID)
		if err != nil {
			return fmt.Errorf("failed to insert project tag relationship: %w", err)
		}
	}
	return nil
}

func (r *ProjectPostgresRepository) getProjectTags(ctx context.Context, projectGID string) ([]*models.TagCompact, error) {
	query := `
		SELECT t.gid, t.resource_type, t.name
		FROM tags t
		INNER JOIN project_tags pt ON t.gid = pt.tag_gid
		WHERE pt.project_gid = $1
		ORDER BY t.name`

	rows, err := r.db.QueryContext(ctx, query, projectGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query project tags: %w", err)
	}
	defer rows.Close()

	var tags []*models.TagCompact
	for rows.Next() {
		tag := &models.TagCompact{}
		err := rows.Scan(&tag.GID, &tag.ResourceType, &tag.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tag: %w", err)
		}
		tags = append(tags, tag)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating tags: %w", err)
	}

	return tags, nil
}

func (r *ProjectPostgresRepository) updateProjectRelationships(ctx context.Context, project *models.ProjectResponse) error {
	// Delete existing relationships
	if err := r.deleteProjectRelationships(ctx, project.GID); err != nil {
		return err
	}

	// Create new relationships
	if len(project.Followers) > 0 {
		if err := r.insertProjectFollowers(ctx, project.GID, project.Followers); err != nil {
			return err
		}
	}

	if len(project.Tags) > 0 {
		if err := r.insertProjectTags(ctx, project.GID, project.Tags); err != nil {
			return err
		}
	}

	return nil
}

func (r *ProjectPostgresRepository) deleteProjectRelationships(ctx context.Context, gid string) error {
	queries := []string{
		`DELETE FROM project_followers WHERE project_gid = $1`,
		`DELETE FROM project_tags WHERE project_gid = $1`,
	}

	for _, query := range queries {
		if _, err := r.db.ExecContext(ctx, query, gid); err != nil {
			return err
		}
	}

	return nil
}

// AddTask adds a task to a project.
func (r *ProjectPostgresRepository) AddTask(ctx context.Context, projectGID, taskGID string) error {
	query := `
		INSERT INTO task_projects (task_gid, project_gid)
		VALUES ($1, $2)
		ON CONFLICT (task_gid, project_gid) DO NOTHING`

	_, err := r.db.ExecContext(ctx, query, taskGID, projectGID)
	if err != nil {
		return fmt.Errorf("failed to add task to project: %w", err)
	}

	return nil
}

// RemoveTask removes a task from a project.
func (r *ProjectPostgresRepository) RemoveTask(ctx context.Context, projectGID, taskGID string) error {
	query := `DELETE FROM task_projects WHERE project_gid = $1 AND task_gid = $2`

	result, err := r.db.ExecContext(ctx, query, projectGID, taskGID)
	if err != nil {
		return fmt.Errorf("failed to remove task from project: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task %s not found in project %s", taskGID, projectGID)
	}

	return nil
}

// ListSections retrieves sections in a project with pagination.
func (r *ProjectPostgresRepository) ListSections(ctx context.Context, projectGID, cursor string, limit int) ([]*models.SectionCompact, string, error) {
	query := `
		SELECT gid, resource_type, name
		FROM sections
		WHERE project_gid = $1 AND gid > $2
		ORDER BY gid
		LIMIT $3`

	rows, err := r.db.QueryContext(ctx, query, projectGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list sections in project: %w", err)
	}
	defer rows.Close()

	var sections []*models.SectionCompact
	var lastGID string

	for rows.Next() {
		section := &models.SectionCompact{}
		err := rows.Scan(&section.GID, &section.ResourceType, &section.Name)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan section: %w", err)
		}
		sections = append(sections, section)
		lastGID = section.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating sections: %w", err)
	}

	nextCursor := ""
	if len(sections) == limit {
		nextCursor = lastGID
	}

	return sections, nextCursor, nil
}

// CreateSection creates a new section in a project.
func (r *ProjectPostgresRepository) CreateSection(ctx context.Context, projectGID string, section *models.SectionCompact) error {
	query := `
		INSERT INTO sections (gid, resource_type, name, project_gid)
		VALUES ($1, $2, $3, $4)`

	_, err := r.db.ExecContext(ctx, query, section.GID, section.ResourceType, section.Name, projectGID)
	if err != nil {
		return fmt.Errorf("failed to create section: %w", err)
	}

	return nil
}

// ListProjectMemberships retrieves project memberships with pagination.
func (r *ProjectPostgresRepository) ListProjectMemberships(ctx context.Context, projectGID, cursor string, limit int) ([]*models.ProjectMembershipCompact, string, error) {
	query := `
		SELECT pm.gid, pm.resource_type, u.gid, u.resource_type, u.name
		FROM project_memberships pm
		INNER JOIN users u ON pm.user_gid = u.gid
		WHERE pm.project_gid = $1 AND pm.gid > $2
		ORDER BY pm.gid
		LIMIT $3`

	rows, err := r.db.QueryContext(ctx, query, projectGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list project memberships: %w", err)
	}
	defer rows.Close()

	var memberships []*models.ProjectMembershipCompact
	var lastGID string

	for rows.Next() {
		membership := &models.ProjectMembershipCompact{}
		user := &models.UserCompact{}
		err := rows.Scan(&membership.GID, &membership.ResourceType, &user.GID, &user.ResourceType, &user.Name)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan project membership: %w", err)
		}
		membership.User = user
		membership.Project = &models.ProjectCompact{GID: projectGID, ResourceType: "project"}
		memberships = append(memberships, membership)
		lastGID = membership.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating project memberships: %w", err)
	}

	nextCursor := ""
	if len(memberships) == limit {
		nextCursor = lastGID
	}

	return memberships, nextCursor, nil
}

// ListStatusUpdates retrieves project status updates with pagination.
func (r *ProjectPostgresRepository) ListStatusUpdates(ctx context.Context, projectGID, cursor string, limit int) ([]*models.ProjectStatusCompact, string, error) {
	query := `
		SELECT gid, resource_type, title
		FROM project_status_updates
		WHERE project_gid = $1 AND gid > $2
		ORDER BY gid
		LIMIT $3`

	rows, err := r.db.QueryContext(ctx, query, projectGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list project status updates: %w", err)
	}
	defer rows.Close()

	var statuses []*models.ProjectStatusCompact
	var lastGID string

	for rows.Next() {
		status := &models.ProjectStatusCompact{}
		err := rows.Scan(&status.GID, &status.ResourceType, &status.Title)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan project status: %w", err)
		}
		statuses = append(statuses, status)
		lastGID = status.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating project statuses: %w", err)
	}

	nextCursor := ""
	if len(statuses) == limit {
		nextCursor = lastGID
	}

	return statuses, nextCursor, nil
}