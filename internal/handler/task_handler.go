// Package handler provides HTTP request handlers for the application.
package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"asana-api/internal/models"
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// TaskHandler handles HTTP requests for task operations.
type TaskHandler struct {
	taskService *service.TaskService
}

// NewTaskHandler creates a new task handler with dependency injection.
func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
	}
}

// CreateTask handles POST /tasks - creates a new task.
// Expects request body: { "data": { ...task fields } }
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse request with data wrapper (Asana API format)
	var wrapper models.TaskRequestWrapper
	if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON with a 'data' field", "invalid_request_body")
		return
	}

	req := wrapper.Data

	// Convert TaskRequest to Task model
	task := h.convertRequestToTask(&req)

	// Generate GID if not provided
	if task.GID == "" {
		task.GID = fmt.Sprintf("task_%d", time.Now().UnixNano())
	}

	if err := h.taskService.CreateTask(ctx, task); err != nil {
		h.handleServiceError(w, err)
		return
	}

	log.Printf("Successfully created task with GID: %s", task.GID)
	h.writeSuccess(w, http.StatusCreated, task)
}

// GetTask handles GET /tasks/{task_gid} - retrieves a task by ID.
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid := vars["task_gid"]
	if gid == "" {
		// Fallback for {gid} parameter
		gid = vars["gid"]
	}
	if gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid task GID", "Task GID is required in the URL path", "invalid_gid")
		return
	}

	task, err := h.taskService.GetTaskByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, task)
}

// ListTasks handles GET /tasks - lists tasks with pagination and filtering.
// Asana requires: exactly one of project, tag, section, user_task_list, or (assignee AND workspace)
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	assignee := r.URL.Query().Get("assignee")
	project := r.URL.Query().Get("project")
	section := r.URL.Query().Get("section")
	tag := r.URL.Query().Get("tag")
	workspace := r.URL.Query().Get("workspace")
	completedSince := r.URL.Query().Get("completed_since")
	modifiedSince := r.URL.Query().Get("modified_since")
	offset := r.URL.Query().Get("offset")

	// Validate required filters per Asana spec:
	// "Must specify exactly one of project, tag, section, user task list, or assignee + workspace"
	hasProject := project != ""
	hasTag := tag != ""
	hasSection := section != ""
	hasAssigneeAndWorkspace := assignee != "" && workspace != ""

	filterCount := 0
	if hasProject {
		filterCount++
	}
	if hasTag {
		filterCount++
	}
	if hasSection {
		filterCount++
	}
	if hasAssigneeAndWorkspace {
		filterCount++
	}

	if filterCount == 0 {
		h.writeError(w, http.StatusBadRequest,
			"Must specify exactly one of project, tag, section, user task list, or assignee + workspace",
			"For more information on API status codes and how to handle them, read the docs on errors: https://developers.asana.com/docs/errors",
			"invalid_request")
		return
	}

	limit := h.parseLimit(r)

	// Build filter options
	filterOpts := service.TaskFilterOptions{
		Assignee:       assignee,
		Project:        project,
		Section:        section,
		Tag:            tag,
		Workspace:      workspace,
		CompletedSince: completedSince,
		ModifiedSince:  modifiedSince,
	}

	tasks, nextOffset, err := h.taskService.ListTasksWithFilter(ctx, filterOpts, offset, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Convert to compact representation (Asana returns compact by default)
	compactTasks := make([]*models.TaskCompact, len(tasks))
	for i, task := range tasks {
		compactTasks[i] = &models.TaskCompact{
			GID:             task.GID,
			ResourceType:    task.ResourceType,
			Name:            task.Name,
			ResourceSubtype: task.ResourceSubtype,
		}
	}

	// Build response with proper pagination - Asana always includes next_page (null if no more)
	h.writeTaskListResponseWithNull(w, compactTasks, nextOffset, limit, "/tasks", r.URL.Query())
}

// UpdateTask handles PUT /tasks/{task_gid} - updates an existing task.
// Expects request body: { "data": { ...fields to update } }
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid := vars["task_gid"]
	if gid == "" {
		gid = vars["gid"]
	}
	if gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid task GID", "Task GID is required in the URL path", "invalid_gid")
		return
	}

	// First, fetch the existing task
	existingTask, err := h.taskService.GetTaskByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Parse request with data wrapper (Asana API format)
	var wrapper struct {
		Data map[string]interface{} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON with a 'data' field", "invalid_request_body")
		return
	}

	updateData := wrapper.Data
	if updateData == nil {
		h.writeError(w, http.StatusBadRequest, "Missing 'data' field in request body", "Request body must contain a 'data' object", "missing_data")
		return
	}

	// Apply updates to the existing task
	if name, ok := updateData["name"].(string); ok {
		existingTask.Name = name
	}
	if notes, ok := updateData["notes"].(string); ok {
		existingTask.Notes = notes
	}
	if completed, ok := updateData["completed"].(bool); ok {
		existingTask.Completed = completed
		if completed && existingTask.CompletedAt == nil {
			now := time.Now().UTC()
			existingTask.CompletedAt = &now
		}
	}
	if dueOn, ok := updateData["due_on"].(string); ok {
		if dueOn == "" {
			existingTask.DueOn = nil
		} else if parsed, err := time.Parse("2006-01-02", dueOn); err == nil {
			existingTask.DueOn = &parsed
		}
	}
	if dueAt, ok := updateData["due_at"].(string); ok {
		if dueAt == "" {
			existingTask.DueAt = nil
		} else if parsed, err := time.Parse(time.RFC3339, dueAt); err == nil {
			existingTask.DueAt = &parsed
		}
	}
	if startOn, ok := updateData["start_on"].(string); ok {
		if startOn == "" {
			existingTask.StartOn = nil
		} else if parsed, err := time.Parse("2006-01-02", startOn); err == nil {
			existingTask.StartOn = &parsed
		}
	}
	if startAt, ok := updateData["start_at"].(string); ok {
		if startAt == "" {
			existingTask.StartAt = nil
		} else if parsed, err := time.Parse(time.RFC3339, startAt); err == nil {
			existingTask.StartAt = &parsed
		}
	}
	if liked, ok := updateData["liked"].(bool); ok {
		existingTask.Liked = liked
	}
	if htmlNotes, ok := updateData["html_notes"].(string); ok {
		existingTask.HTMLNotes = htmlNotes
	}
	if approvalStatus, ok := updateData["approval_status"].(string); ok {
		existingTask.ApprovalStatus = approvalStatus
	}
	// Handle assignee (string GID or null)
	if assigneeVal, exists := updateData["assignee"]; exists {
		if assigneeVal == nil {
			existingTask.Assignee = nil
		} else if assigneeGID, ok := assigneeVal.(string); ok && assigneeGID != "" {
			existingTask.Assignee = &models.UserCompact{GID: assigneeGID, ResourceType: "user"}
		}
	}

	if err := h.taskService.UpdateTask(ctx, existingTask); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return the updated task
	updatedTask, err := h.taskService.GetTaskByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, updatedTask)
}

// DeleteTask handles DELETE /tasks/{task_gid} - deletes a task.
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid := vars["task_gid"]
	if gid == "" {
		gid = vars["gid"]
	}
	if gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid task GID", "Task GID is required in the URL path", "invalid_gid")
		return
	}

	if err := h.taskService.DeleteTask(ctx, gid); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return empty data on successful deletion (Asana spec: EmptyResponse)
	h.writeSuccess(w, http.StatusOK, struct{}{})
}

// convertRequestToTask converts a TaskRequest to a Task model.
func (h *TaskHandler) convertRequestToTask(req *models.TaskRequest) *models.Task {
	task := &models.Task{
		Name:            req.Name,
		ResourceType:    "task",
		ResourceSubtype: req.ResourceSubtype,
		ApprovalStatus:  req.ApprovalStatus,
		Notes:           req.Notes,
		HTMLNotes:       req.HTMLNotes,
	}

	// Set default resource_subtype
	if task.ResourceSubtype == "" {
		task.ResourceSubtype = "default_task"
	}

	// Handle workspace (string GID)
	if req.Workspace != "" {
		task.Workspace = &models.WorkspaceCompact{
			GID:          req.Workspace,
			ResourceType: "workspace",
		}
	}

	// Handle assignee (string GID, nullable)
	if req.Assignee != nil && *req.Assignee != "" {
		task.Assignee = &models.UserCompact{
			GID:          *req.Assignee,
			ResourceType: "user",
		}
	}

	// Handle parent (string GID, nullable)
	if req.Parent != nil && *req.Parent != "" {
		task.Parent = &models.TaskCompact{
			GID:          *req.Parent,
			ResourceType: "task",
		}
	}

	// Handle completed
	if req.Completed != nil {
		task.Completed = *req.Completed
	}

	// Handle liked
	if req.Liked != nil {
		task.Liked = *req.Liked
	}

	// Handle dates
	if req.DueOn != nil && *req.DueOn != "" {
		if parsed, err := time.Parse("2006-01-02", *req.DueOn); err == nil {
			task.DueOn = &parsed
		}
	}
	if req.DueAt != nil && *req.DueAt != "" {
		if parsed, err := time.Parse(time.RFC3339, *req.DueAt); err == nil {
			task.DueAt = &parsed
		}
	}
	if req.StartOn != nil && *req.StartOn != "" {
		if parsed, err := time.Parse("2006-01-02", *req.StartOn); err == nil {
			task.StartOn = &parsed
		}
	}
	if req.StartAt != nil && *req.StartAt != "" {
		if parsed, err := time.Parse(time.RFC3339, *req.StartAt); err == nil {
			task.StartAt = &parsed
		}
	}

	// Handle projects (array of string GIDs)
	if len(req.Projects) > 0 {
		task.Projects = make([]*models.ProjectCompact, len(req.Projects))
		for i, gid := range req.Projects {
			task.Projects[i] = &models.ProjectCompact{
				GID:          gid,
				ResourceType: "project",
			}
		}
	}

	// Handle tags (array of string GIDs)
	if len(req.Tags) > 0 {
		task.Tags = make([]*models.TagCompact, len(req.Tags))
		for i, gid := range req.Tags {
			task.Tags[i] = &models.TagCompact{
				GID:          gid,
				ResourceType: "tag",
			}
		}
	}

	// Handle followers (array of string GIDs)
	if len(req.Followers) > 0 {
		task.Followers = make([]*models.UserCompact, len(req.Followers))
		for i, gid := range req.Followers {
			task.Followers[i] = &models.UserCompact{
				GID:          gid,
				ResourceType: "user",
			}
		}
	}

	// Handle external data
	if req.External != nil {
		task.External = req.External
	}

	return task
}

// writeSuccess writes a successful JSON response.
func (h *TaskHandler) writeSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	WriteSuccess(w, statusCode, data)
}

// writeError writes an error JSON response.
func (h *TaskHandler) writeError(w http.ResponseWriter, statusCode int, message, help, phrase string) {
	WriteError(w, statusCode, message, help, phrase)
}

// handleServiceError handles errors from the service layer and converts them to appropriate HTTP responses.
func (h *TaskHandler) handleServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	errMsg := err.Error()

	// Check for specific error patterns
	if strings.Contains(errMsg, "not found") {
		h.writeError(w, http.StatusNotFound, "Task not found", "The requested task does not exist", "task_not_found")
		return
	}

	if strings.Contains(errMsg, "validation failed") || strings.Contains(errMsg, "required") || strings.Contains(errMsg, "invalid") {
		h.writeError(w, http.StatusBadRequest, errMsg, "Please check your input data", "validation_error")
		return
	}

	// Log the actual error for debugging
	log.Printf("Task service error: %v", err)

	// Default to internal server error for unexpected errors
	h.writeError(w, http.StatusInternalServerError, "Internal server error", "An unexpected error occurred", "internal_error")
}

// ==================== NEW HANDLERS FOR MISSING ENDPOINTS ====================

// GetTasksForProject handles GET /projects/{project_gid}/tasks
func (h *TaskHandler) GetTasksForProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	projectGID := vars["project_gid"]

	if projectGID == "" {
		h.writeError(w, http.StatusBadRequest, "Project GID is required", "Provide a valid project_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	tasks, nextCursor, err := h.taskService.ListTasksByProject(ctx, projectGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeTaskListResponse(w, tasks, nextCursor, limit, fmt.Sprintf("/projects/%s/tasks", projectGID), r.URL.Query())
}

// GetTasksForSection handles GET /sections/{section_gid}/tasks
func (h *TaskHandler) GetTasksForSection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	sectionGID := vars["section_gid"]

	if sectionGID == "" {
		h.writeError(w, http.StatusBadRequest, "Section GID is required", "Provide a valid section_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	tasks, nextCursor, err := h.taskService.ListTasksBySection(ctx, sectionGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeTaskListResponse(w, tasks, nextCursor, limit, fmt.Sprintf("/sections/%s/tasks", sectionGID), r.URL.Query())
}

// GetTasksForTag handles GET /tags/{tag_gid}/tasks
func (h *TaskHandler) GetTasksForTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	tagGID := vars["tag_gid"]

	if tagGID == "" {
		h.writeError(w, http.StatusBadRequest, "Tag GID is required", "Provide a valid tag_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	tasks, nextCursor, err := h.taskService.ListTasksByTag(ctx, tagGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeTaskListResponse(w, tasks, nextCursor, limit, fmt.Sprintf("/tags/%s/tasks", tagGID), r.URL.Query())
}

// GetTasksForUserTaskList handles GET /user_task_lists/{user_task_list_gid}/tasks
func (h *TaskHandler) GetTasksForUserTaskList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	userTaskListGID := vars["user_task_list_gid"]

	if userTaskListGID == "" {
		h.writeError(w, http.StatusBadRequest, "User Task List GID is required", "Provide a valid user_task_list_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	tasks, nextCursor, err := h.taskService.ListTasksByUserTaskList(ctx, userTaskListGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeTaskListResponse(w, tasks, nextCursor, limit, fmt.Sprintf("/user_task_lists/%s/tasks", userTaskListGID), r.URL.Query())
}

// GetTaskByCustomID handles GET /workspaces/{workspace_gid}/tasks/custom_id/{custom_id}
func (h *TaskHandler) GetTaskByCustomID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	workspaceGID := vars["workspace_gid"]
	customID := vars["custom_id"]

	if workspaceGID == "" {
		h.writeError(w, http.StatusBadRequest, "Workspace GID is required", "Provide a valid workspace_gid in the URL path", "invalid_gid")
		return
	}
	if customID == "" {
		h.writeError(w, http.StatusBadRequest, "Custom ID is required", "Provide a valid custom_id in the URL path", "invalid_custom_id")
		return
	}

	task, err := h.taskService.GetTaskByCustomID(ctx, workspaceGID, customID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, task)
}

// SearchTasks handles GET /workspaces/{workspace_gid}/tasks/search
func (h *TaskHandler) SearchTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	workspaceGID := vars["workspace_gid"]

	if workspaceGID == "" {
		h.writeError(w, http.StatusBadRequest, "Workspace GID is required", "Provide a valid workspace_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	// Parse search options from query parameters
	opts := service.TaskSearchOptions{
		Workspace:       workspaceGID,
		Text:            r.URL.Query().Get("text"),
		Assignee:        r.URL.Query().Get("assignee.any"),
		Project:         r.URL.Query().Get("projects.any"),
		Section:         r.URL.Query().Get("sections.any"),
		Tag:             r.URL.Query().Get("tags.any"),
		SortBy:          r.URL.Query().Get("sort_by"),
		SortAscending:   r.URL.Query().Get("sort_ascending") == "true",
		DueDateBefore:   r.URL.Query().Get("due_on.before"),
		DueDateAfter:    r.URL.Query().Get("due_on.after"),
		StartDateBefore: r.URL.Query().Get("start_on.before"),
		StartDateAfter:  r.URL.Query().Get("start_on.after"),
	}

	// Parse boolean filters
	if completedStr := r.URL.Query().Get("completed"); completedStr != "" {
		completed := completedStr == "true"
		opts.IsCompleted = &completed
	}
	if subtaskStr := r.URL.Query().Get("is_subtask"); subtaskStr != "" {
		isSubtask := subtaskStr == "true"
		opts.IsSubtask = &isSubtask
	}

	tasks, nextCursor, err := h.taskService.SearchTasks(ctx, opts, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeTaskListResponse(w, tasks, nextCursor, limit, fmt.Sprintf("/workspaces/%s/tasks/search", workspaceGID), r.URL.Query())
}

// GetSubtasks handles GET /tasks/{task_gid}/subtasks
func (h *TaskHandler) GetSubtasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskGID := vars["task_gid"]

	if taskGID == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	tasks, nextCursor, err := h.taskService.ListSubtasks(ctx, taskGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeTaskListResponse(w, tasks, nextCursor, limit, fmt.Sprintf("/tasks/%s/subtasks", taskGID), r.URL.Query())
}

// CreateSubtask handles POST /tasks/{task_gid}/subtasks
func (h *TaskHandler) CreateSubtask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	parentGID := vars["task_gid"]

	if parentGID == "" {
		h.writeError(w, http.StatusBadRequest, "Parent task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	var wrapper models.TaskRequestWrapper
	if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON with a 'data' field", "invalid_request_body")
		return
	}

	req := wrapper.Data
	task := h.convertRequestToTask(&req)

	if task.GID == "" {
		task.GID = fmt.Sprintf("task_%d", time.Now().UnixNano())
	}

	if err := h.taskService.CreateSubtask(ctx, parentGID, task); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Fetch the complete task to return
	createdTask, err := h.taskService.GetTaskByID(ctx, task.GID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, createdTask)
}

// GetDependencies handles GET /tasks/{task_gid}/dependencies
func (h *TaskHandler) GetDependencies(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskGID := vars["task_gid"]

	if taskGID == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	tasks, nextCursor, err := h.taskService.GetDependencies(ctx, taskGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeTaskListResponse(w, tasks, nextCursor, limit, fmt.Sprintf("/tasks/%s/dependencies", taskGID), r.URL.Query())
}

// GetDependents handles GET /tasks/{task_gid}/dependents
func (h *TaskHandler) GetDependents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskGID := vars["task_gid"]

	if taskGID == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	tasks, nextCursor, err := h.taskService.GetDependents(ctx, taskGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeTaskListResponse(w, tasks, nextCursor, limit, fmt.Sprintf("/tasks/%s/dependents", taskGID), r.URL.Query())
}

// AddDependencies handles POST /tasks/{task_gid}/addDependencies
// Asana API returns {"data": {}} on success
func (h *TaskHandler) AddDependencies(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskGID := vars["task_gid"]

	if taskGID == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	// Parse request body
	var reqBody struct {
		Data struct {
			Dependencies []string `json:"dependencies"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON with a 'data.dependencies' array", "invalid_request_body")
		return
	}

	if len(reqBody.Data.Dependencies) == 0 {
		h.writeError(w, http.StatusBadRequest, "At least one dependency is required", "Provide an array of task GIDs in 'data.dependencies'", "missing_dependencies")
		return
	}

	_, err := h.taskService.AddDependencies(ctx, taskGID, reqBody.Data.Dependencies)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Asana returns empty data object on success
	h.writeSuccess(w, http.StatusOK, struct{}{})
}

// RemoveDependencies handles POST /tasks/{task_gid}/removeDependencies
// Asana API returns {"data": {}} on success
func (h *TaskHandler) RemoveDependencies(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskGID := vars["task_gid"]

	if taskGID == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	// Parse request body
	var reqBody struct {
		Data struct {
			Dependencies []string `json:"dependencies"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON with a 'data.dependencies' array", "invalid_request_body")
		return
	}

	_, err := h.taskService.RemoveDependencies(ctx, taskGID, reqBody.Data.Dependencies)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Asana returns empty data object on success
	h.writeSuccess(w, http.StatusOK, struct{}{})
}

// SetParent handles POST /tasks/{task_gid}/setParent
func (h *TaskHandler) SetParent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskGID := vars["task_gid"]

	if taskGID == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	// Parse request body
	var reqBody struct {
		Data struct {
			Parent       string `json:"parent"`
			InsertBefore string `json:"insert_before"`
			InsertAfter  string `json:"insert_after"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON with a 'data.parent' field", "invalid_request_body")
		return
	}

	task, err := h.taskService.SetParent(ctx, taskGID, reqBody.Data.Parent, reqBody.Data.InsertBefore, reqBody.Data.InsertAfter)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, task)
}

// DuplicateTask handles POST /tasks/{task_gid}/duplicate
// Asana returns a job response: {"data": {"gid": "...", "resource_type": "job", "resource_subtype": "duplicate_task", "status": "...", "new_task": {...}}}
func (h *TaskHandler) DuplicateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskGID := vars["task_gid"]

	if taskGID == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	// Parse request body
	var reqBody struct {
		Data struct {
			Name    string `json:"name"`
			Include string `json:"include"` // Comma-separated list: assignee,attachments,dates,dependencies,followers,notes,parent,projects,subtasks,tags
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	// Parse include options
	var includeOptions []string
	if reqBody.Data.Include != "" {
		includeOptions = strings.Split(reqBody.Data.Include, ",")
		for i := range includeOptions {
			includeOptions[i] = strings.TrimSpace(includeOptions[i])
		}
	}

	newTask, err := h.taskService.DuplicateTask(ctx, taskGID, reqBody.Data.Name, includeOptions)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return job response as per Asana API spec
	// Real Asana returns status "in_progress" initially, but we complete synchronously
	response := struct {
		GID             string `json:"gid"`
		ResourceType    string `json:"resource_type"`
		ResourceSubtype string `json:"resource_subtype"`
		Status          string `json:"status"`
		NewTask         struct {
			GID             string `json:"gid"`
			ResourceType    string `json:"resource_type"`
			Name            string `json:"name"`
			ResourceSubtype string `json:"resource_subtype"`
		} `json:"new_task"`
	}{
		GID:             fmt.Sprintf("job_%d", time.Now().UnixNano()),
		ResourceType:    "job",
		ResourceSubtype: "duplicate_task",
		Status:          "succeeded",
		NewTask: struct {
			GID             string `json:"gid"`
			ResourceType    string `json:"resource_type"`
			Name            string `json:"name"`
			ResourceSubtype string `json:"resource_subtype"`
		}{
			GID:             newTask.GID,
			ResourceType:    "task",
			Name:            newTask.Name,
			ResourceSubtype: newTask.ResourceSubtype,
		},
	}

	h.writeSuccess(w, http.StatusCreated, response)
}

// GetTaskProjects handles GET /tasks/{task_gid}/projects
func (h *TaskHandler) GetTaskProjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskGID := vars["task_gid"]

	if taskGID == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required", "Provide a valid task_gid in the URL path", "invalid_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	projects, nextCursor, err := h.taskService.GetTaskProjects(ctx, taskGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Build response
	response := struct {
		Data     []*models.ProjectCompact `json:"data"`
		NextPage *models.NextPage         `json:"next_page,omitempty"`
	}{
		Data: projects,
	}

	if nextCursor != "" {
		basePath := fmt.Sprintf("/tasks/%s/projects", taskGID)
		queryParams := fmt.Sprintf("limit=%d&offset=%s", limit, nextCursor)
		response.NextPage = &models.NextPage{
			Offset: nextCursor,
			Path:   fmt.Sprintf("%s?%s", basePath, queryParams),
			URI:    fmt.Sprintf("https://app.asana.com/api/1.0%s?%s", basePath, queryParams),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Helper methods

// parseLimit parses the limit query parameter.
func (h *TaskHandler) parseLimit(r *http.Request) int {
	limitStr := r.URL.Query().Get("limit")
	limit := 50 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 100 {
				limit = 100
			}
		}
	}
	return limit
}

// writeTaskListResponse writes a paginated task list response.
func (h *TaskHandler) writeTaskListResponse(w http.ResponseWriter, tasks []*models.Task, nextCursor string, limit int, basePath string, queryParams map[string][]string) {
	// Convert to compact representation
	compactTasks := make([]*models.TaskCompact, len(tasks))
	for i, task := range tasks {
		compactTasks[i] = &models.TaskCompact{
			GID:             task.GID,
			ResourceType:    task.ResourceType,
			Name:            task.Name,
			ResourceSubtype: task.ResourceSubtype,
		}
	}

	h.writeTaskListResponseWithNull(w, compactTasks, nextCursor, limit, basePath, queryParams)
}

// writeTaskListResponseWithNull writes a paginated task list response with next_page always included (null if no more).
// This matches Asana's exact API behavior where next_page is always present.
func (h *TaskHandler) writeTaskListResponseWithNull(w http.ResponseWriter, compactTasks []*models.TaskCompact, nextCursor string, limit int, basePath string, queryParams map[string][]string) {
	// Asana always returns next_page field (null when no more pages)
	type ResponseWithNullNextPage struct {
		Data     []*models.TaskCompact `json:"data"`
		NextPage *models.NextPage      `json:"next_page"` // Always included, null if no more pages
	}

	response := ResponseWithNullNextPage{
		Data:     compactTasks,
		NextPage: nil, // Default to null
	}

	// Ensure data is never null, always empty array
	if response.Data == nil {
		response.Data = []*models.TaskCompact{}
	}

	if nextCursor != "" {
		queryStr := fmt.Sprintf("limit=%d&offset=%s", limit, nextCursor)
		response.NextPage = &models.NextPage{
			Offset: nextCursor,
			Path:   fmt.Sprintf("%s?%s", basePath, queryStr),
			URI:    fmt.Sprintf("https://app.asana.com/api/1.0%s?%s", basePath, queryStr),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
