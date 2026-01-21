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

// TaskFilterOptions contains filter options for listing tasks.
type TaskFilterOptions struct {
	Assignee       string // Filter by assignee GID
	Project        string // Filter by project GID
	Section        string // Filter by section GID
	Workspace      string // Filter by workspace GID
	Tag            string // Filter by tag GID
	CompletedSince string // Only return tasks completed since this time
	ModifiedSince  string // Only return tasks modified since this time
}

// TaskSearchOptions contains options for task search.
type TaskSearchOptions struct {
	Text            string // Full-text search query
	Workspace       string // Required workspace GID
	Assignee        string // Filter by assignee GID
	Project         string // Filter by project GID
	Section         string // Filter by section GID
	Tag             string // Filter by tag GID
	IsCompleted     *bool  // Filter by completion status
	IsSubtask       *bool  // Filter by whether task is a subtask
	SortBy          string // Sort field
	SortAscending   bool   // Sort direction
	DueDateBefore   string // Tasks due before this date
	DueDateAfter    string // Tasks due after this date
	StartDateBefore string // Tasks starting before this date
	StartDateAfter  string // Tasks starting after this date
}

// TaskService provides business logic for task operations.
type TaskService struct {
	taskRepo repository.TaskRepository
}

// NewTaskService creates a new task service with dependency injection.
func NewTaskService(taskRepo repository.TaskRepository) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
	}
}

// CreateTask creates a new task with validation.
func (s *TaskService) CreateTask(ctx context.Context, task *models.Task) error {
	if err := s.validateTaskForCreation(task); err != nil {
		return fmt.Errorf("task validation failed: %w", err)
	}

	// Set default values if not provided
	if task.ResourceType == "" {
		task.ResourceType = "task"
	}
	if task.ResourceSubtype == "" {
		task.ResourceSubtype = "default_task"
	}

	// Set timestamps
	now := time.Now().UTC()
	if task.CreatedAt.IsZero() {
		task.CreatedAt = now
	}
	if task.ModifiedAt.IsZero() {
		task.ModifiedAt = now
	}

	return s.taskRepo.Create(ctx, task)
}

// GetTaskByID retrieves a task by its globally unique identifier.
func (s *TaskService) GetTaskByID(ctx context.Context, gid string) (*models.Task, error) {
	if err := s.validateGID(gid); err != nil {
		return nil, fmt.Errorf("invalid task GID: %w", err)
	}

	task, err := s.taskRepo.GetByID(ctx, gid)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// ListTasks retrieves a paginated list of tasks.
func (s *TaskService) ListTasks(ctx context.Context, cursor string, limit int) ([]*models.Task, string, error) {
	if limit <= 0 {
		limit = 50 // Default limit
	}
	if limit > 100 {
		limit = 100 // Maximum limit
	}

	tasks, nextCursor, err := s.taskRepo.List(ctx, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list tasks: %w", err)
	}

	return tasks, nextCursor, nil
}

// ListTasksWithFilter retrieves a paginated list of tasks with filtering.
func (s *TaskService) ListTasksWithFilter(ctx context.Context, opts TaskFilterOptions, cursor string, limit int) ([]*models.Task, string, error) {
	if limit <= 0 {
		limit = 50 // Default limit
	}
	if limit > 100 {
		limit = 100 // Maximum limit
	}

	tasks, nextCursor, err := s.taskRepo.ListWithFilter(ctx, repository.TaskFilterOptions{
		Assignee:       opts.Assignee,
		Project:        opts.Project,
		Section:        opts.Section,
		Workspace:      opts.Workspace,
		CompletedSince: opts.CompletedSince,
		ModifiedSince:  opts.ModifiedSince,
	}, cursor, limit)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list tasks: %w", err)
	}

	return tasks, nextCursor, nil
}

// UpdateTask updates an existing task with validation.
func (s *TaskService) UpdateTask(ctx context.Context, task *models.Task) error {
	if err := s.validateTaskForUpdate(task); err != nil {
		return fmt.Errorf("task validation failed: %w", err)
	}

	// Set modified timestamp
	task.ModifiedAt = time.Now().UTC()

	return s.taskRepo.Update(ctx, task)
}

// DeleteTask deletes a task by its globally unique identifier.
func (s *TaskService) DeleteTask(ctx context.Context, gid string) error {
	if err := s.validateGID(gid); err != nil {
		return fmt.Errorf("invalid task GID: %w", err)
	}

	return s.taskRepo.Delete(ctx, gid)
}

// validateTaskForCreation validates a task before creation.
func (s *TaskService) validateTaskForCreation(task *models.Task) error {
	if task == nil {
		return errors.New("task cannot be nil")
	}

	if err := s.validateGID(task.GID); err != nil {
		return fmt.Errorf("invalid task GID: %w", err)
	}

	if strings.TrimSpace(task.Name) == "" {
		return errors.New("task name is required")
	}

	if task.Workspace == nil || strings.TrimSpace(task.Workspace.GID) == "" {
		return errors.New("task workspace is required")
	}

	// Validate workspace GID
	if err := s.validateGID(task.Workspace.GID); err != nil {
		return fmt.Errorf("invalid workspace GID: %w", err)
	}

	return nil
}

// validateTaskForUpdate validates a task before update.
func (s *TaskService) validateTaskForUpdate(task *models.Task) error {
	if task == nil {
		return errors.New("task cannot be nil")
	}

	if err := s.validateGID(task.GID); err != nil {
		return fmt.Errorf("invalid task GID: %w", err)
	}

	// For updates, at least one field should be modifiable
	// Basic validation - name cannot be empty if provided
	if task.Name != "" && strings.TrimSpace(task.Name) == "" {
		return errors.New("task name cannot be empty")
	}

	return nil
}

// validateGID validates that a GID is not empty and properly formatted.
func (s *TaskService) validateGID(gid string) error {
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

// ==================== NEW METHODS FOR MISSING ENDPOINTS ====================

// ListTasksByProject retrieves tasks for a specific project.
// GET /projects/{project_gid}/tasks
func (s *TaskService) ListTasksByProject(ctx context.Context, projectGID string, cursor string, limit int) ([]*models.Task, string, error) {
	if err := s.validateGID(projectGID); err != nil {
		return nil, "", fmt.Errorf("invalid project GID: %w", err)
	}

	limit = s.normalizeLimit(limit)
	return s.taskRepo.ListByProject(ctx, projectGID, cursor, limit)
}

// ListTasksBySection retrieves tasks for a specific section.
// GET /sections/{section_gid}/tasks
func (s *TaskService) ListTasksBySection(ctx context.Context, sectionGID string, cursor string, limit int) ([]*models.Task, string, error) {
	if err := s.validateGID(sectionGID); err != nil {
		return nil, "", fmt.Errorf("invalid section GID: %w", err)
	}

	limit = s.normalizeLimit(limit)
	return s.taskRepo.ListBySection(ctx, sectionGID, cursor, limit)
}

// ListTasksByTag retrieves tasks for a specific tag.
// GET /tags/{tag_gid}/tasks
func (s *TaskService) ListTasksByTag(ctx context.Context, tagGID string, cursor string, limit int) ([]*models.Task, string, error) {
	if err := s.validateGID(tagGID); err != nil {
		return nil, "", fmt.Errorf("invalid tag GID: %w", err)
	}

	limit = s.normalizeLimit(limit)
	return s.taskRepo.ListByTag(ctx, tagGID, cursor, limit)
}

// ListTasksByUserTaskList retrieves tasks for a user task list.
// GET /user_task_lists/{user_task_list_gid}/tasks
func (s *TaskService) ListTasksByUserTaskList(ctx context.Context, userTaskListGID string, cursor string, limit int) ([]*models.Task, string, error) {
	if err := s.validateGID(userTaskListGID); err != nil {
		return nil, "", fmt.Errorf("invalid user task list GID: %w", err)
	}

	limit = s.normalizeLimit(limit)
	return s.taskRepo.ListByUserTaskList(ctx, userTaskListGID, cursor, limit)
}

// GetTaskByCustomID retrieves a task by custom ID in a workspace.
// GET /workspaces/{workspace_gid}/tasks/custom_id/{custom_id}
func (s *TaskService) GetTaskByCustomID(ctx context.Context, workspaceGID string, customID string) (*models.Task, error) {
	if err := s.validateGID(workspaceGID); err != nil {
		return nil, fmt.Errorf("invalid workspace GID: %w", err)
	}
	if strings.TrimSpace(customID) == "" {
		return nil, errors.New("custom_id cannot be empty")
	}

	return s.taskRepo.GetByCustomID(ctx, workspaceGID, customID)
}

// SearchTasks searches for tasks based on various criteria.
// GET /workspaces/{workspace_gid}/tasks/search
func (s *TaskService) SearchTasks(ctx context.Context, opts TaskSearchOptions, cursor string, limit int) ([]*models.Task, string, error) {
	if err := s.validateGID(opts.Workspace); err != nil {
		return nil, "", fmt.Errorf("workspace is required for search: %w", err)
	}

	limit = s.normalizeLimit(limit)

	repoOpts := repository.TaskSearchOptions{
		Text:            opts.Text,
		Workspace:       opts.Workspace,
		Assignee:        opts.Assignee,
		Project:         opts.Project,
		Section:         opts.Section,
		Tag:             opts.Tag,
		IsCompleted:     opts.IsCompleted,
		IsSubtask:       opts.IsSubtask,
		SortBy:          opts.SortBy,
		SortAscending:   opts.SortAscending,
		DueDateBefore:   opts.DueDateBefore,
		DueDateAfter:    opts.DueDateAfter,
		StartDateBefore: opts.StartDateBefore,
		StartDateAfter:  opts.StartDateAfter,
	}

	return s.taskRepo.Search(ctx, repoOpts, cursor, limit)
}

// ListSubtasks retrieves subtasks for a specific task.
// GET /tasks/{task_gid}/subtasks
func (s *TaskService) ListSubtasks(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error) {
	if err := s.validateGID(taskGID); err != nil {
		return nil, "", fmt.Errorf("invalid task GID: %w", err)
	}

	limit = s.normalizeLimit(limit)
	return s.taskRepo.ListSubtasks(ctx, taskGID, cursor, limit)
}

// CreateSubtask creates a subtask under a parent task.
// POST /tasks/{task_gid}/subtasks
func (s *TaskService) CreateSubtask(ctx context.Context, parentGID string, task *models.Task) error {
	if err := s.validateGID(parentGID); err != nil {
		return fmt.Errorf("invalid parent task GID: %w", err)
	}

	// Verify parent exists
	_, err := s.taskRepo.GetByID(ctx, parentGID)
	if err != nil {
		return fmt.Errorf("parent task not found: %w", err)
	}

	// Validate subtask
	if task == nil {
		return errors.New("task cannot be nil")
	}
	if strings.TrimSpace(task.Name) == "" {
		return errors.New("subtask name is required")
	}

	// Set defaults
	if task.ResourceType == "" {
		task.ResourceType = "task"
	}
	if task.ResourceSubtype == "" {
		task.ResourceSubtype = "default_task"
	}
	now := time.Now().UTC()
	if task.CreatedAt.IsZero() {
		task.CreatedAt = now
	}
	if task.ModifiedAt.IsZero() {
		task.ModifiedAt = now
	}

	return s.taskRepo.CreateSubtask(ctx, parentGID, task)
}

// GetDependencies retrieves tasks that a task depends on.
// GET /tasks/{task_gid}/dependencies
func (s *TaskService) GetDependencies(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error) {
	if err := s.validateGID(taskGID); err != nil {
		return nil, "", fmt.Errorf("invalid task GID: %w", err)
	}

	limit = s.normalizeLimit(limit)
	return s.taskRepo.GetDependencies(ctx, taskGID, cursor, limit)
}

// GetDependents retrieves tasks that depend on a task.
// GET /tasks/{task_gid}/dependents
func (s *TaskService) GetDependents(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.Task, string, error) {
	if err := s.validateGID(taskGID); err != nil {
		return nil, "", fmt.Errorf("invalid task GID: %w", err)
	}

	limit = s.normalizeLimit(limit)
	return s.taskRepo.GetDependents(ctx, taskGID, cursor, limit)
}

// AddDependencies adds dependencies to a task.
// POST /tasks/{task_gid}/addDependencies
func (s *TaskService) AddDependencies(ctx context.Context, taskGID string, dependencyGIDs []string) (map[string]interface{}, error) {
	if err := s.validateGID(taskGID); err != nil {
		return nil, fmt.Errorf("invalid task GID: %w", err)
	}

	// Verify task exists
	_, err := s.taskRepo.GetByID(ctx, taskGID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}

	// Validate dependency GIDs
	for _, depGID := range dependencyGIDs {
		if err := s.validateGID(depGID); err != nil {
			return nil, fmt.Errorf("invalid dependency GID %s: %w", depGID, err)
		}
	}

	if err := s.taskRepo.AddDependencies(ctx, taskGID, dependencyGIDs); err != nil {
		return nil, err
	}

	// Return dependencies as per Asana spec
	deps, _, _ := s.taskRepo.GetDependencies(ctx, taskGID, "", 100)
	result := make([]map[string]string, len(deps))
	for i, dep := range deps {
		result[i] = map[string]string{"gid": dep.GID, "resource_type": "task"}
	}

	return map[string]interface{}{"dependencies": result}, nil
}

// RemoveDependencies removes dependencies from a task.
// POST /tasks/{task_gid}/removeDependencies
func (s *TaskService) RemoveDependencies(ctx context.Context, taskGID string, dependencyGIDs []string) (map[string]interface{}, error) {
	if err := s.validateGID(taskGID); err != nil {
		return nil, fmt.Errorf("invalid task GID: %w", err)
	}

	// Verify task exists
	_, err := s.taskRepo.GetByID(ctx, taskGID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}

	if err := s.taskRepo.RemoveDependencies(ctx, taskGID, dependencyGIDs); err != nil {
		return nil, err
	}

	// Return remaining dependencies
	deps, _, _ := s.taskRepo.GetDependencies(ctx, taskGID, "", 100)
	result := make([]map[string]string, len(deps))
	for i, dep := range deps {
		result[i] = map[string]string{"gid": dep.GID, "resource_type": "task"}
	}

	return map[string]interface{}{"dependencies": result}, nil
}

// SetParent sets the parent of a task (makes it a subtask).
// POST /tasks/{task_gid}/setParent
func (s *TaskService) SetParent(ctx context.Context, taskGID string, parentGID string, insertBefore string, insertAfter string) (*models.Task, error) {
	if err := s.validateGID(taskGID); err != nil {
		return nil, fmt.Errorf("invalid task GID: %w", err)
	}

	// Parent can be empty (to remove parent)
	if parentGID != "" {
		if err := s.validateGID(parentGID); err != nil {
			return nil, fmt.Errorf("invalid parent GID: %w", err)
		}

		// Verify parent exists
		_, err := s.taskRepo.GetByID(ctx, parentGID)
		if err != nil {
			return nil, fmt.Errorf("parent task not found: %w", err)
		}

		// Prevent self-reference
		if taskGID == parentGID {
			return nil, errors.New("task cannot be its own parent")
		}
	}

	if err := s.taskRepo.SetParent(ctx, taskGID, parentGID, insertBefore, insertAfter); err != nil {
		return nil, err
	}

	return s.taskRepo.GetByID(ctx, taskGID)
}

// DuplicateTask duplicates a task.
// POST /tasks/{task_gid}/duplicate
func (s *TaskService) DuplicateTask(ctx context.Context, taskGID string, name string, includeOptions []string) (*models.Task, error) {
	if err := s.validateGID(taskGID); err != nil {
		return nil, fmt.Errorf("invalid task GID: %w", err)
	}

	// Verify task exists
	_, err := s.taskRepo.GetByID(ctx, taskGID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}

	return s.taskRepo.Duplicate(ctx, taskGID, name, includeOptions)
}

// GetTaskProjects retrieves projects that a task belongs to.
// GET /tasks/{task_gid}/projects
func (s *TaskService) GetTaskProjects(ctx context.Context, taskGID string, cursor string, limit int) ([]*models.ProjectCompact, string, error) {
	if err := s.validateGID(taskGID); err != nil {
		return nil, "", fmt.Errorf("invalid task GID: %w", err)
	}

	// Verify task exists
	_, err := s.taskRepo.GetByID(ctx, taskGID)
	if err != nil {
		return nil, "", fmt.Errorf("task not found: %w", err)
	}

	limit = s.normalizeLimit(limit)
	return s.taskRepo.GetTaskProjects(ctx, taskGID, cursor, limit)
}

// normalizeLimit normalizes the limit parameter.
func (s *TaskService) normalizeLimit(limit int) int {
	if limit <= 0 {
		return 50 // Default limit
	}
	if limit > 100 {
		return 100 // Maximum limit
	}
	return limit
}
