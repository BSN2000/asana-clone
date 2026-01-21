// Package repository provides data access layer for the application.
package repository

import (
	"context"

	"asana-api/internal/models"
)

// TaskFilterOptions contains filter options for listing tasks.
type TaskFilterOptions struct {
	Assignee       string // Filter by assignee GID
	Project        string // Filter by project GID
	Section        string // Filter by section GID
	Workspace      string // Filter by workspace GID
	Tag            string // Filter by tag GID
	CompletedSince string // Only return tasks completed since this time (ISO 8601)
	ModifiedSince  string // Only return tasks modified since this time (ISO 8601)
}

// TaskSearchOptions contains options for task search.
type TaskSearchOptions struct {
	Text           string // Full-text search query
	Workspace      string // Required workspace GID
	Assignee       string // Filter by assignee GID
	Project        string // Filter by project GID
	Section        string // Filter by section GID
	Tag            string // Filter by tag GID
	IsCompleted    *bool  // Filter by completion status
	IsSubtask      *bool  // Filter by whether task is a subtask
	SortBy         string // Sort field (due_date, created_at, modified_at, likes, etc.)
	SortAscending  bool   // Sort direction
	DueDateBefore  string // Tasks due before this date
	DueDateAfter   string // Tasks due after this date
	StartDateBefore string // Tasks starting before this date
	StartDateAfter string // Tasks starting after this date
}

// TaskRepository defines the interface for task data operations.
type TaskRepository interface {
	// Create inserts a new task into the database.
	Create(ctx context.Context, task *models.Task) error

	// GetByID retrieves a task by its globally unique identifier.
	GetByID(ctx context.Context, gid string) (*models.Task, error)

	// List retrieves a paginated list of tasks.
	// Returns tasks, next cursor for pagination, and any error.
	List(ctx context.Context, cursor string, limit int) ([]*models.Task, string, error)

	// ListWithFilter retrieves a paginated list of tasks with filtering.
	ListWithFilter(ctx context.Context, opts TaskFilterOptions, cursor string, limit int) ([]*models.Task, string, error)

	// Update modifies an existing task in the database.
	Update(ctx context.Context, task *models.Task) error

	// Delete removes a task from the database by its globally unique identifier.
	Delete(ctx context.Context, gid string) error

	// ==================== NEW METHODS FOR MISSING ENDPOINTS ====================

	// ListByProject retrieves tasks for a specific project.
	// GET /projects/{project_gid}/tasks
	ListByProject(ctx context.Context, projectGID string, cursor string, limit int) ([]*models.Task, string, error)

	// ListBySection retrieves tasks for a specific section.
	// GET /sections/{section_gid}/tasks
	ListBySection(ctx context.Context, sectionGID string, cursor string, limit int) ([]*models.Task, string, error)

	// ListByTag retrieves tasks for a specific tag.
	// GET /tags/{tag_gid}/tasks
	ListByTag(ctx context.Context, tagGID string, cursor string, limit int) ([]*models.Task, string, error)

	// ListByUserTaskList retrieves tasks for a user task list.
	// GET /user_task_lists/{user_task_list_gid}/tasks
	ListByUserTaskList(ctx context.Context, userTaskListGID string, cursor string, limit int) ([]*models.Task, string, error)

	// GetByCustomID retrieves a task by custom ID in a workspace.
	// GET /workspaces/{workspace_gid}/tasks/custom_id/{custom_id}
	GetByCustomID(ctx context.Context, workspaceGID string, customID string) (*models.Task, error)

	// Search searches for tasks based on various criteria.
	// GET /workspaces/{workspace_gid}/tasks/search
	Search(ctx context.Context, opts TaskSearchOptions, cursor string, limit int) ([]*models.Task, string, error)

	// ListSubtasks retrieves subtasks for a specific task.
	// GET /tasks/{task_gid}/subtasks
	ListSubtasks(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error)

	// CreateSubtask creates a subtask under a parent task.
	// POST /tasks/{task_gid}/subtasks
	CreateSubtask(ctx context.Context, parentGID string, task *models.Task) error

	// GetDependencies retrieves tasks that a task depends on.
	// GET /tasks/{task_gid}/dependencies
	GetDependencies(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error)

	// GetDependents retrieves tasks that depend on a task.
	// GET /tasks/{task_gid}/dependents
	GetDependents(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error)

	// AddDependencies adds dependencies to a task.
	// POST /tasks/{task_gid}/addDependencies
	AddDependencies(ctx context.Context, taskGID string, dependencyGIDs []string) error

	// RemoveDependencies removes dependencies from a task.
	// POST /tasks/{task_gid}/removeDependencies
	RemoveDependencies(ctx context.Context, taskGID string, dependencyGIDs []string) error

	// SetParent sets the parent of a task (makes it a subtask).
	// POST /tasks/{task_gid}/setParent
	SetParent(ctx context.Context, taskGID string, parentGID string, insertBefore string, insertAfter string) error

	// Duplicate duplicates a task.
	// POST /tasks/{task_gid}/duplicate
	Duplicate(ctx context.Context, taskGID string, name string, includeOptions []string) (*models.Task, error)

	// GetTaskProjects retrieves projects that a task belongs to.
	// GET /tasks/{task_gid}/projects
	GetTaskProjects(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.ProjectCompact, string, error)
}
