// Package repository provides data access layer for the application.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"asana-api/internal/models"
)

// TaskPostgresRepository implements TaskRepository using PostgreSQL.
type TaskPostgresRepository struct {
	db *sql.DB
}

// NewTaskPostgresRepository creates a new PostgreSQL-based task repository.
func NewTaskPostgresRepository(db *sql.DB) TaskRepository {
	return &TaskPostgresRepository{
		db: db,
	}
}

// Create inserts a new task into the database.
func (r *TaskPostgresRepository) Create(ctx context.Context, task *models.Task) error {
	// Use only essential fields to debug issues
	query := `
		INSERT INTO tasks (
			gid, resource_type, name, resource_subtype,
			completed, created_at, modified_at, notes,
			workspace_gid
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	// Set default values
	resourceType := "task"
	if task.ResourceType != "" {
		resourceType = task.ResourceType
	}

	resourceSubtype := "default_task"
	if task.ResourceSubtype != "" {
		resourceSubtype = task.ResourceSubtype
	}

	workspaceGID := ""
	if task.Workspace != nil {
		workspaceGID = task.Workspace.GID
	}

	_, err := r.db.ExecContext(ctx, query,
		task.GID, resourceType, task.Name, resourceSubtype,
		task.Completed, task.CreatedAt, task.ModifiedAt, task.Notes,
		workspaceGID,
	)

	if err != nil {
		log.Printf("Task creation failed: %v", err)
		return fmt.Errorf("failed to create task: %w", err)
	}

	log.Printf("Successfully created task with GID: %s", task.GID)
	return nil
}

// GetByID retrieves a task by its globally unique identifier.
func (r *TaskPostgresRepository) GetByID(ctx context.Context, gid string) (*models.Task, error) {
	query := `
		SELECT
			gid, resource_type, name, resource_subtype,
			completed, created_at, modified_at, notes,
			workspace_gid, assignee_gid, due_on, due_at,
			start_on, start_at, html_notes, liked, completed_at,
			approval_status
		FROM tasks
		WHERE gid = $1`

	task := &models.Task{}
	var workspaceGID, assigneeGID, approvalStatus, notes, htmlNotes sql.NullString
	var dueOn, dueAt, startOn, startAt, completedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, gid).Scan(
		&task.GID, &task.ResourceType, &task.Name, &task.ResourceSubtype,
		&task.Completed, &task.CreatedAt, &task.ModifiedAt, &notes,
		&workspaceGID, &assigneeGID, &dueOn, &dueAt,
		&startOn, &startAt, &htmlNotes, &task.Liked, &completedAt,
		&approvalStatus,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("task with gid %s not found: %w", gid, err)
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// Populate nullable string fields
	if notes.Valid {
		task.Notes = notes.String
	}
	if htmlNotes.Valid {
		task.HTMLNotes = htmlNotes.String
	}

	// Populate workspace relationship
	if workspaceGID.Valid {
		task.Workspace = &models.WorkspaceCompact{GID: workspaceGID.String}
	}

	// Populate assignee relationship
	if assigneeGID.Valid {
		task.Assignee = &models.UserCompact{GID: assigneeGID.String, ResourceType: "user"}
	}

	// Populate date fields
	if dueOn.Valid {
		task.DueOn = &dueOn.Time
	}
	if dueAt.Valid {
		task.DueAt = &dueAt.Time
	}
	if startOn.Valid {
		task.StartOn = &startOn.Time
	}
	if startAt.Valid {
		task.StartAt = &startAt.Time
	}
	if completedAt.Valid {
		task.CompletedAt = &completedAt.Time
	}

	// Populate approval status
	if approvalStatus.Valid {
		task.ApprovalStatus = approvalStatus.String
	}

	return task, nil
}

// List retrieves a paginated list of tasks.
func (r *TaskPostgresRepository) List(ctx context.Context, cursor string, limit int) ([]*models.Task, string, error) {
	query := `
		SELECT
			gid, resource_type, name, resource_subtype,
			completed, created_at, modified_at, notes,
			workspace_gid, assignee_gid, due_on, due_at,
			start_on, start_at, html_notes, liked, completed_at,
			approval_status
		FROM tasks
		WHERE gid > $1
		ORDER BY gid
		LIMIT $2`

	rows, err := r.db.QueryContext(ctx, query, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*models.Task
	var lastGID string

	for rows.Next() {
		task := &models.Task{}
		var workspaceGID, assigneeGID, approvalStatus, notes, htmlNotes sql.NullString
		var dueOn, dueAt, startOn, startAt, completedAt sql.NullTime

		err := rows.Scan(
			&task.GID, &task.ResourceType, &task.Name, &task.ResourceSubtype,
			&task.Completed, &task.CreatedAt, &task.ModifiedAt, &notes,
			&workspaceGID, &assigneeGID, &dueOn, &dueAt,
			&startOn, &startAt, &htmlNotes, &task.Liked, &completedAt,
			&approvalStatus,
		)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan task: %w", err)
		}

		// Populate nullable string fields
		if notes.Valid {
			task.Notes = notes.String
		}
		if htmlNotes.Valid {
			task.HTMLNotes = htmlNotes.String
		}

		// Populate workspace relationship
		if workspaceGID.Valid {
			task.Workspace = &models.WorkspaceCompact{GID: workspaceGID.String}
		}

		// Populate assignee relationship
		if assigneeGID.Valid {
			task.Assignee = &models.UserCompact{GID: assigneeGID.String, ResourceType: "user"}
		}

		// Populate date fields
		if dueOn.Valid {
			task.DueOn = &dueOn.Time
		}
		if dueAt.Valid {
			task.DueAt = &dueAt.Time
		}
		if startOn.Valid {
			task.StartOn = &startOn.Time
		}
		if startAt.Valid {
			task.StartAt = &startAt.Time
		}
		if completedAt.Valid {
			task.CompletedAt = &completedAt.Time
		}

		// Populate approval status
		if approvalStatus.Valid {
			task.ApprovalStatus = approvalStatus.String
		}

		tasks = append(tasks, task)
		lastGID = task.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating tasks: %w", err)
	}

	// Set next cursor
	nextCursor := ""
	if len(tasks) == limit {
		nextCursor = lastGID
	}

	return tasks, nextCursor, nil
}

// ListWithFilter retrieves a paginated list of tasks with filtering.
func (r *TaskPostgresRepository) ListWithFilter(ctx context.Context, opts TaskFilterOptions, cursor string, limit int) ([]*models.Task, string, error) {
	// Build query with filters
	baseQuery := `
		SELECT DISTINCT
			t.gid, t.resource_type, t.name, t.resource_subtype,
			t.completed, t.created_at, t.modified_at, t.notes,
			t.workspace_gid
		FROM tasks t`

	var joins []string
	var conditions []string
	var args []interface{}
	argIndex := 1

	// Join with task_projects if filtering by project
	if opts.Project != "" {
		joins = append(joins, "INNER JOIN task_projects tp ON t.gid = tp.task_gid")
		conditions = append(conditions, fmt.Sprintf("tp.project_gid = $%d", argIndex))
		args = append(args, opts.Project)
		argIndex++
	}

	// Filter by assignee
	if opts.Assignee != "" {
		conditions = append(conditions, fmt.Sprintf("t.assignee_gid = $%d", argIndex))
		args = append(args, opts.Assignee)
		argIndex++
	}

	// Filter by workspace
	if opts.Workspace != "" {
		conditions = append(conditions, fmt.Sprintf("t.workspace_gid = $%d", argIndex))
		args = append(args, opts.Workspace)
		argIndex++
	}

	// Filter by section (requires join)
	if opts.Section != "" {
		joins = append(joins, "INNER JOIN section_tasks st ON t.gid = st.task_gid")
		conditions = append(conditions, fmt.Sprintf("st.section_gid = $%d", argIndex))
		args = append(args, opts.Section)
		argIndex++
	}

	// Filter by completed_since
	if opts.CompletedSince != "" {
		if parsedTime, err := time.Parse(time.RFC3339, opts.CompletedSince); err == nil {
			conditions = append(conditions, fmt.Sprintf("(t.completed = false OR t.completed_at >= $%d)", argIndex))
			args = append(args, parsedTime)
			argIndex++
		}
	}

	// Filter by modified_since
	if opts.ModifiedSince != "" {
		if parsedTime, err := time.Parse(time.RFC3339, opts.ModifiedSince); err == nil {
			conditions = append(conditions, fmt.Sprintf("t.modified_at >= $%d", argIndex))
			args = append(args, parsedTime)
			argIndex++
		}
	}

	// Cursor pagination
	conditions = append(conditions, fmt.Sprintf("t.gid > $%d", argIndex))
	args = append(args, cursor)
	argIndex++

	// Build full query
	query := baseQuery
	for _, join := range joins {
		query += " " + join
	}
	if len(conditions) > 0 {
		query += " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " AND " + conditions[i]
		}
	}
	query += " ORDER BY t.gid"
	query += fmt.Sprintf(" LIMIT $%d", argIndex)
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list tasks with filter: %w", err)
	}
	defer rows.Close()

	var tasks []*models.Task
	var lastGID string

	for rows.Next() {
		task := &models.Task{}
		var workspaceGID sql.NullString

		err := rows.Scan(
			&task.GID, &task.ResourceType, &task.Name, &task.ResourceSubtype,
			&task.Completed, &task.CreatedAt, &task.ModifiedAt, &task.Notes,
			&workspaceGID,
		)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan task: %w", err)
		}

		// Populate workspace relationship
		if workspaceGID.Valid {
			task.Workspace = &models.WorkspaceCompact{GID: workspaceGID.String}
		}

		tasks = append(tasks, task)
		lastGID = task.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating tasks: %w", err)
	}

	// Set next cursor
	nextCursor := ""
	if len(tasks) == limit {
		nextCursor = lastGID
	}

	return tasks, nextCursor, nil
}

// Update modifies an existing task in the database.
func (r *TaskPostgresRepository) Update(ctx context.Context, task *models.Task) error {
	query := `
		UPDATE tasks SET
			resource_type = $2, name = $3, resource_subtype = $4,
			completed = $5, modified_at = $6, notes = $7,
			workspace_gid = $8, assignee_gid = $9, due_on = $10,
			due_at = $11, start_on = $12, start_at = $13,
			html_notes = $14, liked = $15, completed_at = $16,
			approval_status = $17
		WHERE gid = $1`

	workspaceGID := ""
	if task.Workspace != nil {
		workspaceGID = task.Workspace.GID
	}

	var assigneeGID sql.NullString
	if task.Assignee != nil && task.Assignee.GID != "" {
		assigneeGID = sql.NullString{String: task.Assignee.GID, Valid: true}
	}

	var dueOn, dueAt, startOn, startAt, completedAt sql.NullTime
	if task.DueOn != nil {
		dueOn = sql.NullTime{Time: *task.DueOn, Valid: true}
	}
	if task.DueAt != nil {
		dueAt = sql.NullTime{Time: *task.DueAt, Valid: true}
	}
	if task.StartOn != nil {
		startOn = sql.NullTime{Time: *task.StartOn, Valid: true}
	}
	if task.StartAt != nil {
		startAt = sql.NullTime{Time: *task.StartAt, Valid: true}
	}
	if task.CompletedAt != nil {
		completedAt = sql.NullTime{Time: *task.CompletedAt, Valid: true}
	}

	var approvalStatus sql.NullString
	if task.ApprovalStatus != "" {
		approvalStatus = sql.NullString{String: task.ApprovalStatus, Valid: true}
	}

	result, err := r.db.ExecContext(ctx, query,
		task.GID, task.ResourceType, task.Name, task.ResourceSubtype,
		task.Completed, task.ModifiedAt, task.Notes,
		workspaceGID, assigneeGID, dueOn,
		dueAt, startOn, startAt,
		task.HTMLNotes, task.Liked, completedAt,
		approvalStatus,
	)

	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task with gid %s not found", task.GID)
	}

	// Update relationships
	if err := r.updateTaskRelationships(ctx, task); err != nil {
		return fmt.Errorf("failed to update task relationships: %w", err)
	}

	return nil
}

// Delete removes a task from the database by its globally unique identifier.
func (r *TaskPostgresRepository) Delete(ctx context.Context, gid string) error {
	// Delete relationships first
	if err := r.deleteTaskRelationships(ctx, gid); err != nil {
		return fmt.Errorf("failed to delete task relationships: %w", err)
	}

	query := `DELETE FROM tasks WHERE gid = $1`

	result, err := r.db.ExecContext(ctx, query, gid)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task with gid %s not found", gid)
	}

	return nil
}

// Helper functions for relationships

func (r *TaskPostgresRepository) createTaskRelationships(ctx context.Context, task *models.Task) error {
	// Insert project relationships
	if len(task.Projects) > 0 {
		if err := r.insertTaskProjects(ctx, task.GID, task.Projects); err != nil {
			return err
		}
	}

	// Insert tag relationships
	if len(task.Tags) > 0 {
		if err := r.insertTaskTags(ctx, task.GID, task.Tags); err != nil {
			return err
		}
	}

	// Insert follower relationships
	if len(task.Followers) > 0 {
		if err := r.insertTaskFollowers(ctx, task.GID, task.Followers); err != nil {
			return err
		}
	}

	// Insert dependency relationships
	if len(task.Dependencies) > 0 {
		if err := r.insertTaskDependencies(ctx, task.GID, task.Dependencies); err != nil {
			return err
		}
	}

	// Insert like relationships
	if len(task.Likes) > 0 {
		if err := r.insertTaskLikes(ctx, task.GID, task.Likes); err != nil {
			return err
		}
	}

	return nil
}

func (r *TaskPostgresRepository) loadTaskRelationships(ctx context.Context, task *models.Task) error {
	var err error

	if task.Projects, err = r.getTaskProjects(ctx, task.GID); err != nil {
		return err
	}
	if task.Tags, err = r.getTaskTags(ctx, task.GID); err != nil {
		return err
	}
	if task.Followers, err = r.getTaskFollowers(ctx, task.GID); err != nil {
		return err
	}
	if task.Dependencies, err = r.getTaskDependencies(ctx, task.GID); err != nil {
		return err
	}
	if task.Likes, err = r.getTaskLikes(ctx, task.GID); err != nil {
		return err
	}

	return nil
}

func (r *TaskPostgresRepository) updateTaskRelationships(ctx context.Context, task *models.Task) error {
	// Delete existing relationships
	if err := r.deleteTaskRelationships(ctx, task.GID); err != nil {
		return err
	}

	// Create new relationships
	return r.createTaskRelationships(ctx, task)
}

func (r *TaskPostgresRepository) deleteTaskRelationships(ctx context.Context, gid string) error {
	queries := []string{
		`DELETE FROM task_projects WHERE task_gid = $1`,
		`DELETE FROM task_tags WHERE task_gid = $1`,
		`DELETE FROM task_followers WHERE task_gid = $1`,
		`DELETE FROM task_dependencies WHERE task_gid = $1`,
		`DELETE FROM task_likes WHERE task_gid = $1`,
	}

	for _, query := range queries {
		if _, err := r.db.ExecContext(ctx, query, gid); err != nil {
			return err
		}
	}

	return nil
}

// Relationship management implementations

func (r *TaskPostgresRepository) insertTaskProjects(ctx context.Context, taskGID string, projects []*models.ProjectCompact) error {
	if len(projects) == 0 {
		return nil
	}

	query := `
		INSERT INTO task_projects (task_gid, project_gid)
		VALUES ($1, $2)
		ON CONFLICT (task_gid, project_gid) DO NOTHING`

	for _, project := range projects {
		if project == nil {
			continue
		}
		_, err := r.db.ExecContext(ctx, query, taskGID, project.GID)
		if err != nil {
			return fmt.Errorf("failed to insert task project relationship: %w", err)
		}
	}
	return nil
}

func (r *TaskPostgresRepository) getTaskProjects(ctx context.Context, taskGID string) ([]*models.ProjectCompact, error) {
	query := `
		SELECT p.gid, p.resource_type, p.name
		FROM projects p
		INNER JOIN task_projects tp ON p.gid = tp.project_gid
		WHERE tp.task_gid = $1
		ORDER BY p.name`

	rows, err := r.db.QueryContext(ctx, query, taskGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query task projects: %w", err)
	}
	defer rows.Close()

	var projects []*models.ProjectCompact
	for rows.Next() {
		project := &models.ProjectCompact{}
		err := rows.Scan(&project.GID, &project.ResourceType, &project.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}
		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating projects: %w", err)
	}

	return projects, nil
}

func (r *TaskPostgresRepository) insertTaskTags(ctx context.Context, taskGID string, tags []*models.TagCompact) error {
	if len(tags) == 0 {
		return nil
	}

	query := `
		INSERT INTO task_tags (task_gid, tag_gid)
		VALUES ($1, $2)
		ON CONFLICT (task_gid, tag_gid) DO NOTHING`

	for _, tag := range tags {
		if tag == nil {
			continue
		}
		_, err := r.db.ExecContext(ctx, query, taskGID, tag.GID)
		if err != nil {
			return fmt.Errorf("failed to insert task tag relationship: %w", err)
		}
	}
	return nil
}

func (r *TaskPostgresRepository) getTaskTags(ctx context.Context, taskGID string) ([]*models.TagCompact, error) {
	query := `
		SELECT t.gid, t.resource_type, t.name
		FROM tags t
		INNER JOIN task_tags tt ON t.gid = tt.tag_gid
		WHERE tt.task_gid = $1
		ORDER BY t.name`

	rows, err := r.db.QueryContext(ctx, query, taskGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query task tags: %w", err)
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

func (r *TaskPostgresRepository) insertTaskFollowers(ctx context.Context, taskGID string, followers []*models.UserCompact) error {
	if len(followers) == 0 {
		return nil
	}

	query := `
		INSERT INTO task_followers (task_gid, user_gid)
		VALUES ($1, $2)
		ON CONFLICT (task_gid, user_gid) DO NOTHING`

	for _, follower := range followers {
		if follower == nil {
			continue
		}
		_, err := r.db.ExecContext(ctx, query, taskGID, follower.GID)
		if err != nil {
			return fmt.Errorf("failed to insert task follower relationship: %w", err)
		}
	}
	return nil
}

func (r *TaskPostgresRepository) getTaskFollowers(ctx context.Context, taskGID string) ([]*models.UserCompact, error) {
	query := `
		SELECT u.gid, u.resource_type, u.name
		FROM users u
		INNER JOIN task_followers tf ON u.gid = tf.user_gid
		WHERE tf.task_gid = $1
		ORDER BY u.name`

	rows, err := r.db.QueryContext(ctx, query, taskGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query task followers: %w", err)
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

func (r *TaskPostgresRepository) insertTaskDependencies(ctx context.Context, taskGID string, dependencies []*models.AsanaResource) error {
	if len(dependencies) == 0 {
		return nil
	}

	query := `
		INSERT INTO task_dependencies (task_gid, dependency_gid)
		VALUES ($1, $2)
		ON CONFLICT (task_gid, dependency_gid) DO NOTHING`

	for _, dependency := range dependencies {
		if dependency == nil {
			continue
		}
		_, err := r.db.ExecContext(ctx, query, taskGID, dependency.GID)
		if err != nil {
			return fmt.Errorf("failed to insert task dependency relationship: %w", err)
		}
	}
	return nil
}

func (r *TaskPostgresRepository) getTaskDependencies(ctx context.Context, taskGID string) ([]*models.AsanaResource, error) {
	query := `
		SELECT dependency_gid, 'task' as resource_type
		FROM task_dependencies
		WHERE task_gid = $1
		ORDER BY dependency_gid`

	rows, err := r.db.QueryContext(ctx, query, taskGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query task dependencies: %w", err)
	}
	defer rows.Close()

	var dependencies []*models.AsanaResource
	for rows.Next() {
		dependency := &models.AsanaResource{}
		err := rows.Scan(&dependency.GID, &dependency.ResourceType)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dependency: %w", err)
		}
		dependencies = append(dependencies, dependency)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating dependencies: %w", err)
	}

	return dependencies, nil
}

func (r *TaskPostgresRepository) insertTaskLikes(ctx context.Context, taskGID string, likes []*models.Like) error {
	if len(likes) == 0 {
		return nil
	}

	query := `
		INSERT INTO task_likes (task_gid, user_gid)
		VALUES ($1, (SELECT gid FROM users WHERE gid = $2))
		ON CONFLICT (task_gid, user_gid) DO NOTHING`

	for _, like := range likes {
		if like == nil || like.User == nil {
			continue
		}
		_, err := r.db.ExecContext(ctx, query, taskGID, like.User.GID)
		if err != nil {
			return fmt.Errorf("failed to insert task like: %w", err)
		}
	}
	return nil
}

func (r *TaskPostgresRepository) getTaskLikes(ctx context.Context, taskGID string) ([]*models.Like, error) {
	query := `
		SELECT u.gid, u.resource_type, u.name, tl.created_at
		FROM users u
		INNER JOIN task_likes tl ON u.gid = tl.user_gid
		WHERE tl.task_gid = $1
		ORDER BY tl.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, taskGID)
	if err != nil {
		return nil, fmt.Errorf("failed to query task likes: %w", err)
	}
	defer rows.Close()

	var likes []*models.Like
	for rows.Next() {
		user := &models.UserCompact{}
		like := &models.Like{User: user}
		err := rows.Scan(&user.GID, &user.ResourceType, &user.Name, &like.GID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan like: %w", err)
		}
		likes = append(likes, like)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating likes: %w", err)
	}

	return likes, nil
}

// Helper functions for nullable types

func getGID(obj interface{}) sql.NullString {
	switch v := obj.(type) {
	case *models.UserCompact:
		if v != nil {
			return sql.NullString{String: v.GID, Valid: true}
		}
	case *models.SectionCompact:
		if v != nil {
			return sql.NullString{String: v.GID, Valid: true}
		}
	case *models.TaskCompact:
		if v != nil {
			return sql.NullString{String: v.GID, Valid: true}
		}
	case *models.WorkspaceCompact:
		if v != nil {
			return sql.NullString{String: v.GID, Valid: true}
		}
	case *models.CustomTypeCompact:
		if v != nil {
			return sql.NullString{String: v.GID, Valid: true}
		}
	case *models.CustomTypeStatusOptionCompact:
		if v != nil {
			return sql.NullString{String: v.GID, Valid: true}
		}
	}
	return sql.NullString{Valid: false}
}

func getExternalGID(external *models.TaskExternal) sql.NullString {
	if external != nil {
		return sql.NullString{String: external.GID, Valid: true}
	}
	return sql.NullString{Valid: false}
}

func getExternalData(external *models.TaskExternal) sql.NullString {
	if external != nil {
		return sql.NullString{String: external.Data, Valid: true}
	}
	return sql.NullString{Valid: false}
}

func nullTimeToTimePtr(nt sql.NullTime) *time.Time {
	if nt.Valid {
		return &nt.Time
	}
	return nil
}

func nullFloat64ToFloat64Ptr(nf sql.NullFloat64) *float64 {
	if nf.Valid {
		return &nf.Float64
	}
	return nil
}

// ==================== NEW METHODS FOR MISSING ENDPOINTS ====================

// ListByProject retrieves tasks for a specific project.
// GET /projects/{project_gid}/tasks
func (r *TaskPostgresRepository) ListByProject(ctx context.Context, projectGID string, cursor string, limit int) ([]*models.Task, string, error) {
	query := `
		SELECT DISTINCT
			t.gid, t.resource_type, t.name, t.resource_subtype,
			t.completed, t.created_at, t.modified_at, t.notes,
			t.workspace_gid
		FROM tasks t
		INNER JOIN task_projects tp ON t.gid = tp.task_gid
		WHERE tp.project_gid = $1 AND t.gid > $2
		ORDER BY t.gid
		LIMIT $3`

	return r.listTasksWithQuery(ctx, query, []interface{}{projectGID, cursor, limit}, limit)
}

// ListBySection retrieves tasks for a specific section.
// GET /sections/{section_gid}/tasks
func (r *TaskPostgresRepository) ListBySection(ctx context.Context, sectionGID string, cursor string, limit int) ([]*models.Task, string, error) {
	query := `
		SELECT DISTINCT
			t.gid, t.resource_type, t.name, t.resource_subtype,
			t.completed, t.created_at, t.modified_at, t.notes,
			t.workspace_gid
		FROM tasks t
		INNER JOIN task_projects tp ON t.gid = tp.task_gid
		WHERE tp.section_gid = $1 AND t.gid > $2
		ORDER BY t.gid
		LIMIT $3`

	return r.listTasksWithQuery(ctx, query, []interface{}{sectionGID, cursor, limit}, limit)
}

// ListByTag retrieves tasks for a specific tag.
// GET /tags/{tag_gid}/tasks
func (r *TaskPostgresRepository) ListByTag(ctx context.Context, tagGID string, cursor string, limit int) ([]*models.Task, string, error) {
	query := `
		SELECT DISTINCT
			t.gid, t.resource_type, t.name, t.resource_subtype,
			t.completed, t.created_at, t.modified_at, t.notes,
			t.workspace_gid
		FROM tasks t
		INNER JOIN task_tags tt ON t.gid = tt.task_gid
		WHERE tt.tag_gid = $1 AND t.gid > $2
		ORDER BY t.gid
		LIMIT $3`

	return r.listTasksWithQuery(ctx, query, []interface{}{tagGID, cursor, limit}, limit)
}

// ListByUserTaskList retrieves tasks for a user task list.
// GET /user_task_lists/{user_task_list_gid}/tasks
func (r *TaskPostgresRepository) ListByUserTaskList(ctx context.Context, userTaskListGID string, cursor string, limit int) ([]*models.Task, string, error) {
	// User task list is typically the user's "My Tasks" which contains tasks assigned to them
	// The userTaskListGID format is typically "user_gid:workspace_gid"
	// For now, we'll treat it as filtering by assignee in a workspace
	query := `
		SELECT DISTINCT
			t.gid, t.resource_type, t.name, t.resource_subtype,
			t.completed, t.created_at, t.modified_at, t.notes,
			t.workspace_gid
		FROM tasks t
		INNER JOIN user_task_lists utl ON t.assignee_gid = utl.user_gid AND t.workspace_gid = utl.workspace_gid
		WHERE utl.gid = $1 AND t.gid > $2
		ORDER BY t.gid
		LIMIT $3`

	// Fallback: if user_task_lists table doesn't exist, use assignee-based query
	tasks, nextCursor, err := r.listTasksWithQuery(ctx, query, []interface{}{userTaskListGID, cursor, limit}, limit)
	if err != nil {
		// Fallback to simpler query treating userTaskListGID as user_gid
		fallbackQuery := `
			SELECT DISTINCT
				t.gid, t.resource_type, t.name, t.resource_subtype,
				t.completed, t.created_at, t.modified_at, t.notes,
				t.workspace_gid
			FROM tasks t
			WHERE t.assignee_gid = $1 AND t.gid > $2
			ORDER BY t.gid
			LIMIT $3`
		return r.listTasksWithQuery(ctx, fallbackQuery, []interface{}{userTaskListGID, cursor, limit}, limit)
	}
	return tasks, nextCursor, nil
}

// GetByCustomID retrieves a task by custom ID in a workspace.
// GET /workspaces/{workspace_gid}/tasks/custom_id/{custom_id}
func (r *TaskPostgresRepository) GetByCustomID(ctx context.Context, workspaceGID string, customID string) (*models.Task, error) {
	query := `
		SELECT
			gid, resource_type, name, resource_subtype,
			completed, created_at, modified_at, notes,
			workspace_gid
		FROM tasks
		WHERE workspace_gid = $1 AND external_gid = $2`

	task := &models.Task{}
	var workspaceGIDResult sql.NullString

	err := r.db.QueryRowContext(ctx, query, workspaceGID, customID).Scan(
		&task.GID, &task.ResourceType, &task.Name, &task.ResourceSubtype,
		&task.Completed, &task.CreatedAt, &task.ModifiedAt, &task.Notes,
		&workspaceGIDResult,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("task with custom_id %s not found in workspace %s: %w", customID, workspaceGID, err)
		}
		return nil, fmt.Errorf("failed to get task by custom_id: %w", err)
	}

	if workspaceGIDResult.Valid {
		task.Workspace = &models.WorkspaceCompact{GID: workspaceGIDResult.String, ResourceType: "workspace"}
	}

	return task, nil
}

// Search searches for tasks based on various criteria.
// GET /workspaces/{workspace_gid}/tasks/search
func (r *TaskPostgresRepository) Search(ctx context.Context, opts TaskSearchOptions, cursor string, limit int) ([]*models.Task, string, error) {
	baseQuery := `
		SELECT DISTINCT
			t.gid, t.resource_type, t.name, t.resource_subtype,
			t.completed, t.created_at, t.modified_at, t.notes,
			t.workspace_gid
		FROM tasks t`

	var joins []string
	var conditions []string
	var args []interface{}
	argIndex := 1

	// Required workspace filter
	if opts.Workspace != "" {
		conditions = append(conditions, fmt.Sprintf("t.workspace_gid = $%d", argIndex))
		args = append(args, opts.Workspace)
		argIndex++
	}

	// Text search
	if opts.Text != "" {
		conditions = append(conditions, fmt.Sprintf("(t.name ILIKE $%d OR t.notes ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+opts.Text+"%")
		argIndex++
	}

	// Assignee filter
	if opts.Assignee != "" {
		conditions = append(conditions, fmt.Sprintf("t.assignee_gid = $%d", argIndex))
		args = append(args, opts.Assignee)
		argIndex++
	}

	// Project filter
	if opts.Project != "" {
		joins = append(joins, "INNER JOIN task_projects tp ON t.gid = tp.task_gid")
		conditions = append(conditions, fmt.Sprintf("tp.project_gid = $%d", argIndex))
		args = append(args, opts.Project)
		argIndex++
	}

	// Section filter
	if opts.Section != "" {
		if opts.Project == "" {
			joins = append(joins, "INNER JOIN task_projects tp ON t.gid = tp.task_gid")
		}
		conditions = append(conditions, fmt.Sprintf("tp.section_gid = $%d", argIndex))
		args = append(args, opts.Section)
		argIndex++
	}

	// Tag filter
	if opts.Tag != "" {
		joins = append(joins, "INNER JOIN task_tags tt ON t.gid = tt.task_gid")
		conditions = append(conditions, fmt.Sprintf("tt.tag_gid = $%d", argIndex))
		args = append(args, opts.Tag)
		argIndex++
	}

	// Completion filter
	if opts.IsCompleted != nil {
		conditions = append(conditions, fmt.Sprintf("t.completed = $%d", argIndex))
		args = append(args, *opts.IsCompleted)
		argIndex++
	}

	// Subtask filter
	if opts.IsSubtask != nil {
		if *opts.IsSubtask {
			conditions = append(conditions, "t.parent_gid IS NOT NULL")
		} else {
			conditions = append(conditions, "t.parent_gid IS NULL")
		}
	}

	// Due date filters
	if opts.DueDateBefore != "" {
		if parsedTime, err := time.Parse("2006-01-02", opts.DueDateBefore); err == nil {
			conditions = append(conditions, fmt.Sprintf("t.due_on < $%d", argIndex))
			args = append(args, parsedTime)
			argIndex++
		}
	}
	if opts.DueDateAfter != "" {
		if parsedTime, err := time.Parse("2006-01-02", opts.DueDateAfter); err == nil {
			conditions = append(conditions, fmt.Sprintf("t.due_on > $%d", argIndex))
			args = append(args, parsedTime)
			argIndex++
		}
	}

	// Start date filters
	if opts.StartDateBefore != "" {
		if parsedTime, err := time.Parse("2006-01-02", opts.StartDateBefore); err == nil {
			conditions = append(conditions, fmt.Sprintf("t.start_on < $%d", argIndex))
			args = append(args, parsedTime)
			argIndex++
		}
	}
	if opts.StartDateAfter != "" {
		if parsedTime, err := time.Parse("2006-01-02", opts.StartDateAfter); err == nil {
			conditions = append(conditions, fmt.Sprintf("t.start_on > $%d", argIndex))
			args = append(args, parsedTime)
			argIndex++
		}
	}

	// Cursor pagination
	conditions = append(conditions, fmt.Sprintf("t.gid > $%d", argIndex))
	args = append(args, cursor)
	argIndex++

	// Build query
	query := baseQuery
	for _, join := range joins {
		query += " " + join
	}
	if len(conditions) > 0 {
		query += " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " AND " + conditions[i]
		}
	}

	// Sort
	sortField := "t.gid"
	switch opts.SortBy {
	case "due_date":
		sortField = "t.due_on"
	case "created_at":
		sortField = "t.created_at"
	case "modified_at":
		sortField = "t.modified_at"
	case "likes":
		sortField = "t.num_likes"
	}
	sortDir := "ASC"
	if !opts.SortAscending {
		sortDir = "DESC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s, t.gid", sortField, sortDir)
	query += fmt.Sprintf(" LIMIT $%d", argIndex)
	args = append(args, limit)

	return r.listTasksWithQuery(ctx, query, args, limit)
}

// ListSubtasks retrieves subtasks for a specific task.
// GET /tasks/{task_gid}/subtasks
func (r *TaskPostgresRepository) ListSubtasks(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error) {
	query := `
		SELECT
			gid, resource_type, name, resource_subtype,
			completed, created_at, modified_at, notes,
			workspace_gid
		FROM tasks
		WHERE parent_gid = $1 AND gid > $2
		ORDER BY gid
		LIMIT $3`

	return r.listTasksWithQuery(ctx, query, []interface{}{taskGID, cursor, limit}, limit)
}

// CreateSubtask creates a subtask under a parent task.
// POST /tasks/{task_gid}/subtasks
func (r *TaskPostgresRepository) CreateSubtask(ctx context.Context, parentGID string, task *models.Task) error {
	// Set the parent reference
	task.Parent = &models.TaskCompact{GID: parentGID, ResourceType: "task"}

	// Create the task with parent_gid set
	query := `
		INSERT INTO tasks (
			gid, resource_type, name, resource_subtype,
			completed, created_at, modified_at, notes,
			workspace_gid, parent_gid
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	resourceType := "task"
	if task.ResourceType != "" {
		resourceType = task.ResourceType
	}

	resourceSubtype := "default_task"
	if task.ResourceSubtype != "" {
		resourceSubtype = task.ResourceSubtype
	}

	workspaceGID := ""
	if task.Workspace != nil {
		workspaceGID = task.Workspace.GID
	}

	_, err := r.db.ExecContext(ctx, query,
		task.GID, resourceType, task.Name, resourceSubtype,
		task.Completed, task.CreatedAt, task.ModifiedAt, task.Notes,
		workspaceGID, parentGID,
	)

	if err != nil {
		return fmt.Errorf("failed to create subtask: %w", err)
	}

	// Update parent's num_subtasks
	_, err = r.db.ExecContext(ctx, `UPDATE tasks SET num_subtasks = num_subtasks + 1 WHERE gid = $1`, parentGID)
	if err != nil {
		log.Printf("Warning: failed to update num_subtasks for parent %s: %v", parentGID, err)
	}

	return nil
}

// GetDependencies retrieves tasks that a task depends on.
// GET /tasks/{task_gid}/dependencies
func (r *TaskPostgresRepository) GetDependencies(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error) {
	query := `
		SELECT
			t.gid, t.resource_type, t.name, t.resource_subtype,
			t.completed, t.created_at, t.modified_at, t.notes,
			t.workspace_gid
		FROM tasks t
		INNER JOIN task_dependencies td ON t.gid = td.dependency_gid
		WHERE td.task_gid = $1 AND t.gid > $2
		ORDER BY t.gid
		LIMIT $3`

	return r.listTasksWithQuery(ctx, query, []interface{}{taskGID, cursor, limit}, limit)
}

// GetDependents retrieves tasks that depend on a task.
// GET /tasks/{task_gid}/dependents
func (r *TaskPostgresRepository) GetDependents(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error) {
	query := `
		SELECT
			t.gid, t.resource_type, t.name, t.resource_subtype,
			t.completed, t.created_at, t.modified_at, t.notes,
			t.workspace_gid
		FROM tasks t
		INNER JOIN task_dependencies td ON t.gid = td.task_gid
		WHERE td.dependency_gid = $1 AND t.gid > $2
		ORDER BY t.gid
		LIMIT $3`

	return r.listTasksWithQuery(ctx, query, []interface{}{taskGID, cursor, limit}, limit)
}

// AddDependencies adds dependencies to a task.
// POST /tasks/{task_gid}/addDependencies
func (r *TaskPostgresRepository) AddDependencies(ctx context.Context, taskGID string, dependencyGIDs []string) error {
	if len(dependencyGIDs) == 0 {
		return nil
	}

	query := `
		INSERT INTO task_dependencies (task_gid, dependency_gid)
		VALUES ($1, $2)
		ON CONFLICT (task_gid, dependency_gid) DO NOTHING`

	for _, depGID := range dependencyGIDs {
		_, err := r.db.ExecContext(ctx, query, taskGID, depGID)
		if err != nil {
			return fmt.Errorf("failed to add dependency %s to task %s: %w", depGID, taskGID, err)
		}
	}

	return nil
}

// RemoveDependencies removes dependencies from a task.
// POST /tasks/{task_gid}/removeDependencies
func (r *TaskPostgresRepository) RemoveDependencies(ctx context.Context, taskGID string, dependencyGIDs []string) error {
	if len(dependencyGIDs) == 0 {
		return nil
	}

	query := `DELETE FROM task_dependencies WHERE task_gid = $1 AND dependency_gid = $2`

	for _, depGID := range dependencyGIDs {
		_, err := r.db.ExecContext(ctx, query, taskGID, depGID)
		if err != nil {
			return fmt.Errorf("failed to remove dependency %s from task %s: %w", depGID, taskGID, err)
		}
	}

	return nil
}

// SetParent sets the parent of a task (makes it a subtask).
// POST /tasks/{task_gid}/setParent
func (r *TaskPostgresRepository) SetParent(ctx context.Context, taskGID string, parentGID string, insertBefore string, insertAfter string) error {
	// Get the old parent GID first to update num_subtasks
	var oldParentGID sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT parent_gid FROM tasks WHERE gid = $1`, taskGID).Scan(&oldParentGID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("failed to get old parent: %w", err)
	}

	// Update the parent_gid
	var query string
	var args []interface{}
	if parentGID == "" {
		// Remove parent (make it a top-level task)
		query = `UPDATE tasks SET parent_gid = NULL WHERE gid = $1`
		args = []interface{}{taskGID}
	} else {
		query = `UPDATE tasks SET parent_gid = $1 WHERE gid = $2`
		args = []interface{}{parentGID, taskGID}
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to set parent: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("task with gid %s not found", taskGID)
	}

	// Update num_subtasks counters
	if oldParentGID.Valid && oldParentGID.String != parentGID {
		_, _ = r.db.ExecContext(ctx, `UPDATE tasks SET num_subtasks = GREATEST(num_subtasks - 1, 0) WHERE gid = $1`, oldParentGID.String)
	}
	if parentGID != "" && parentGID != oldParentGID.String {
		_, _ = r.db.ExecContext(ctx, `UPDATE tasks SET num_subtasks = num_subtasks + 1 WHERE gid = $1`, parentGID)
	}

	return nil
}

// Duplicate duplicates a task.
// POST /tasks/{task_gid}/duplicate
func (r *TaskPostgresRepository) Duplicate(ctx context.Context, taskGID string, name string, includeOptions []string) (*models.Task, error) {
	// Get the original task
	original, err := r.GetByID(ctx, taskGID)
	if err != nil {
		return nil, fmt.Errorf("failed to get original task: %w", err)
	}

	// Create a new task based on the original
	newTask := &models.Task{
		GID:             fmt.Sprintf("task_%d", time.Now().UnixNano()),
		ResourceType:    "task",
		Name:            name,
		ResourceSubtype: original.ResourceSubtype,
		Notes:           original.Notes,
		HTMLNotes:       original.HTMLNotes,
		Workspace:       original.Workspace,
		CreatedAt:       time.Now().UTC(),
		ModifiedAt:      time.Now().UTC(),
	}

	// Default to copying name if not provided
	if newTask.Name == "" {
		newTask.Name = original.Name + " (copy)"
	}

	// Check which options to include
	includeMap := make(map[string]bool)
	for _, opt := range includeOptions {
		includeMap[opt] = true
	}

	// Copy assignee if requested
	if includeMap["assignee"] {
		newTask.Assignee = original.Assignee
	}

	// Copy dates if requested
	if includeMap["dates"] {
		newTask.DueAt = original.DueAt
		newTask.DueOn = original.DueOn
		newTask.StartAt = original.StartAt
		newTask.StartOn = original.StartOn
	}

	// Create the new task
	if err := r.Create(ctx, newTask); err != nil {
		return nil, fmt.Errorf("failed to create duplicate task: %w", err)
	}

	// Copy projects if requested
	if includeMap["projects"] && len(original.Projects) > 0 {
		if err := r.insertTaskProjects(ctx, newTask.GID, original.Projects); err != nil {
			log.Printf("Warning: failed to copy projects: %v", err)
		}
	}

	// Copy tags if requested
	if includeMap["tags"] {
		tags, _ := r.getTaskTags(ctx, taskGID)
		if len(tags) > 0 {
			if err := r.insertTaskTags(ctx, newTask.GID, tags); err != nil {
				log.Printf("Warning: failed to copy tags: %v", err)
			}
		}
	}

	// Copy followers if requested
	if includeMap["followers"] {
		followers, _ := r.getTaskFollowers(ctx, taskGID)
		if len(followers) > 0 {
			if err := r.insertTaskFollowers(ctx, newTask.GID, followers); err != nil {
				log.Printf("Warning: failed to copy followers: %v", err)
			}
		}
	}

	// Copy dependencies if requested
	if includeMap["dependencies"] {
		deps, _ := r.getTaskDependencies(ctx, taskGID)
		if len(deps) > 0 {
			if err := r.insertTaskDependencies(ctx, newTask.GID, deps); err != nil {
				log.Printf("Warning: failed to copy dependencies: %v", err)
			}
		}
	}

	// Copy subtasks if requested
	if includeMap["subtasks"] {
		subtasks, _, _ := r.ListSubtasks(ctx, taskGID, "", 1000)
		for _, subtask := range subtasks {
			newSubtask := &models.Task{
				GID:             fmt.Sprintf("task_%d_%d", time.Now().UnixNano(), len(subtask.GID)),
				ResourceType:    "task",
				Name:            subtask.Name,
				ResourceSubtype: subtask.ResourceSubtype,
				Notes:           subtask.Notes,
				Workspace:       subtask.Workspace,
				CreatedAt:       time.Now().UTC(),
				ModifiedAt:      time.Now().UTC(),
			}
			if err := r.CreateSubtask(ctx, newTask.GID, newSubtask); err != nil {
				log.Printf("Warning: failed to copy subtask: %v", err)
			}
		}
	}

	// Fetch the complete new task
	return r.GetByID(ctx, newTask.GID)
}

// GetTaskProjects retrieves projects that a task belongs to.
// GET /tasks/{task_gid}/projects
func (r *TaskPostgresRepository) GetTaskProjects(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.ProjectCompact, string, error) {
	query := `
		SELECT p.gid, p.resource_type, p.name
		FROM projects p
		INNER JOIN task_projects tp ON p.gid = tp.project_gid
		WHERE tp.task_gid = $1 AND p.gid > $2
		ORDER BY p.gid
		LIMIT $3`

	rows, err := r.db.QueryContext(ctx, query, taskGID, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to query task projects: %w", err)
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

// listTasksWithQuery is a helper function for listing tasks with a custom query.
func (r *TaskPostgresRepository) listTasksWithQuery(ctx context.Context, query string, args []interface{}, limit int) ([]*models.Task, string, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*models.Task
	var lastGID string

	for rows.Next() {
		task := &models.Task{}
		var workspaceGID sql.NullString

		err := rows.Scan(
			&task.GID, &task.ResourceType, &task.Name, &task.ResourceSubtype,
			&task.Completed, &task.CreatedAt, &task.ModifiedAt, &task.Notes,
			&workspaceGID,
		)
		if err != nil {
			return nil, "", fmt.Errorf("failed to scan task: %w", err)
		}

		if workspaceGID.Valid {
			task.Workspace = &models.WorkspaceCompact{GID: workspaceGID.String, ResourceType: "workspace"}
		}

		tasks = append(tasks, task)
		lastGID = task.GID
	}

	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("error iterating tasks: %w", err)
	}

	nextCursor := ""
	if len(tasks) == limit {
		nextCursor = lastGID
	}

	return tasks, nextCursor, nil
}
