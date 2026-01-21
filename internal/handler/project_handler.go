// Package handler provides HTTP request handlers for the application.
package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"asana-api/internal/models"
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// ProjectHandler handles HTTP requests for project operations.
type ProjectHandler struct {
	projectService *service.ProjectService
}

// NewProjectHandler creates a new project handler with dependency injection.
func NewProjectHandler(projectService *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
	}
}

// CreateProject handles POST /projects - creates a new project.
func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Support both wrapped {"data": {...}} and unwrapped {...} request bodies
	var wrapper struct {
		Data models.ProjectRequest `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	req := wrapper.Data

	// Generate a proper GID (replace spaces with underscores)
	gid := strings.ReplaceAll(req.Name, " ", "_") + "_project"

	// Convert request to response model
	project := &models.ProjectResponse{
		GID:          gid,
		ResourceType: "project",
		Name:         req.Name,
		Workspace: &models.WorkspaceCompact{
			GID: req.Workspace,
		},
		Notes:       req.Notes,
		Color:       req.Color,
		DefaultView: req.DefaultView,
		Layout:      req.Layout,
	}

	if req.Owner != "" {
		project.Owner = &models.UserCompact{GID: req.Owner}
	}

	if req.DueDate != nil {
		project.DueDate = req.DueDate
	}

	if req.StartOn != nil {
		project.StartOn = req.StartOn
	}

	if req.Public != nil {
		project.Public = *req.Public
	}

	// Convert follower GIDs to UserCompact objects
	if len(req.Followers) > 0 {
		project.Followers = make([]*models.UserCompact, len(req.Followers))
		for i, gid := range req.Followers {
			project.Followers[i] = &models.UserCompact{GID: gid}
		}
	}

	// Convert tag GIDs to TagCompact objects
	if len(req.Tags) > 0 {
		project.Tags = make([]*models.TagCompact, len(req.Tags))
		for i, gid := range req.Tags {
			project.Tags[i] = &models.TagCompact{GID: gid}
		}
	}

	if err := h.projectService.CreateProject(ctx, project); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, project)
}

// GetProject handles GET /projects/{project_gid} - retrieves a project by ID.
func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid := vars["project_gid"]
	if gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid project GID", "Project GID is required in the URL path", "invalid_gid")
		return
	}

	project, err := h.projectService.GetProjectByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, project)
}

// ListProjects handles GET /projects - lists projects with pagination.
func (h *ProjectHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	workspaceGID := r.URL.Query().Get("workspace")
	archivedStr := r.URL.Query().Get("archived")
	cursor := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")

	limit := 50 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 100 {
				limit = 100 // max limit
			}
		}
	}

	var archived *bool
	if archivedStr != "" {
		if parsedArchived, err := strconv.ParseBool(archivedStr); err == nil {
			archived = &parsedArchived
		}
	}

	projects, nextCursor, err := h.projectService.ListProjects(ctx, workspaceGID, archived, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := models.ProjectsResponse{
		Data: projects,
	}
	if nextCursor != "" {
		response.Next = nextCursor
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.writeError(w, http.StatusInternalServerError, "Failed to encode response", "Internal encoding error", "encoding_error")
		return
	}
}

// UpdateProject handles PUT /projects/{project_gid} - updates an existing project.
func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid := vars["project_gid"]
	if gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid project GID", "Project GID is required in the URL path", "invalid_gid")
		return
	}

	// Support wrapped {"data": {...}} request body
	var wrapper struct {
		Data models.ProjectRequest `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}
	req := wrapper.Data

	// Get existing project
	existing, err := h.projectService.GetProjectByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Update fields from request
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Notes != "" {
		existing.Notes = req.Notes
	}
	if req.Color != "" {
		existing.Color = req.Color
	}
	if req.DefaultView != "" {
		existing.DefaultView = req.DefaultView
	}
	if req.Layout != "" {
		existing.Layout = req.Layout
	}
	if req.DueDate != nil {
		existing.DueDate = req.DueDate
	}
	if req.StartOn != nil {
		existing.StartOn = req.StartOn
	}
	if req.Public != nil {
		existing.Public = *req.Public
	}
	if req.Owner != "" {
		existing.Owner = &models.UserCompact{GID: req.Owner}
	}

	// Update followers if provided
	if len(req.Followers) > 0 {
		existing.Followers = make([]*models.UserCompact, len(req.Followers))
		for i, followerGID := range req.Followers {
			existing.Followers[i] = &models.UserCompact{GID: followerGID}
		}
	}

	// Update tags if provided
	if len(req.Tags) > 0 {
		existing.Tags = make([]*models.TagCompact, len(req.Tags))
		for i, tagGID := range req.Tags {
			existing.Tags[i] = &models.TagCompact{GID: tagGID}
		}
	}

	if err := h.projectService.UpdateProject(ctx, existing); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return the updated project
	updatedProject, err := h.projectService.GetProjectByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, updatedProject)
}

// DeleteProject handles DELETE /projects/{project_gid} - deletes a project.
func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid := vars["project_gid"]
	if gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid project GID", "Project GID is required in the URL path", "invalid_gid")
		return
	}

	if err := h.projectService.DeleteProject(ctx, gid); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return empty data on successful deletion
	h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

// writeSuccess writes a successful JSON response.
func (h *ProjectHandler) writeSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	WriteSuccess(w, statusCode, data)
}

// writeError writes an error JSON response.
func (h *ProjectHandler) writeError(w http.ResponseWriter, statusCode int, message, help, phrase string) {
	WriteError(w, statusCode, message, help, phrase)
}

// handleServiceError handles errors from the service layer and converts them to appropriate HTTP responses.
func (h *ProjectHandler) handleServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	errMsg := err.Error()

	// Check for specific error patterns
	if strings.Contains(errMsg, "not found") {
		h.writeError(w, http.StatusNotFound, "Project not found", "The requested project does not exist", "project_not_found")
		return
	}

	if strings.Contains(errMsg, "validation failed") || strings.Contains(errMsg, "required") || strings.Contains(errMsg, "invalid") {
		h.writeError(w, http.StatusBadRequest, errMsg, "Please check your input data", "validation_error")
		return
	}

	// Log the actual error for debugging
	fmt.Printf("Project service error: %v\n", err)

	// Default to internal server error for unexpected errors
	h.writeError(w, http.StatusInternalServerError, "Internal server error", "An unexpected error occurred", "internal_error")
}

// AddTaskToProject handles POST /projects/{project_gid}/addTask
func (h *ProjectHandler) AddTaskToProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	projectGID := vars["project_gid"]
	if projectGID == "" {
		h.writeError(w, http.StatusBadRequest, "Project GID is required", "Provide a valid project GID in the URL path", "missing_project_gid")
		return
	}

	var req struct {
		Data struct {
			Task string `json:"task"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	if req.Data.Task == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required in data.task", "Provide a valid task GID", "missing_task_gid")
		return
	}

	if err := h.projectService.AddTask(ctx, projectGID, req.Data.Task); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

// RemoveTaskFromProject handles POST /projects/{project_gid}/removeTask
func (h *ProjectHandler) RemoveTaskFromProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	projectGID := vars["project_gid"]
	if projectGID == "" {
		h.writeError(w, http.StatusBadRequest, "Project GID is required", "Provide a valid project GID in the URL path", "missing_project_gid")
		return
	}

	var req struct {
		Data struct {
			Task string `json:"task"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	if req.Data.Task == "" {
		h.writeError(w, http.StatusBadRequest, "Task GID is required in data.task", "Provide a valid task GID", "missing_task_gid")
		return
	}

	if err := h.projectService.RemoveTask(ctx, projectGID, req.Data.Task); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

// ListProjectSections handles GET /projects/{project_gid}/sections
func (h *ProjectHandler) ListProjectSections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	projectGID := vars["project_gid"]
	if projectGID == "" {
		h.writeError(w, http.StatusBadRequest, "Project GID is required", "Provide a valid project GID in the URL path", "missing_project_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	sections, nextCursor, err := h.projectService.ListSections(ctx, projectGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"data": sections,
	}
	if nextCursor != "" {
		response["next_page"] = h.buildNextPage(r, nextCursor, limit)
	} else {
		response["next_page"] = nil
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// CreateProjectSection handles POST /projects/{project_gid}/sections
func (h *ProjectHandler) CreateProjectSection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	projectGID := vars["project_gid"]
	if projectGID == "" {
		h.writeError(w, http.StatusBadRequest, "Project GID is required", "Provide a valid project GID in the URL path", "missing_project_gid")
		return
	}

	var req struct {
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	if req.Data.Name == "" {
		h.writeError(w, http.StatusBadRequest, "Section name is required in data.name", "Provide a valid section name", "missing_section_name")
		return
	}

	// Generate GID for the new section
	gid := strings.ReplaceAll(req.Data.Name, " ", "_") + "_section_" + projectGID

	section := &models.SectionCompact{
		GID:          gid,
		ResourceType: "section",
		Name:         req.Data.Name,
	}

	if err := h.projectService.CreateSection(ctx, projectGID, section); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, section)
}

// ListProjectMemberships handles GET /projects/{project_gid}/project_memberships
func (h *ProjectHandler) ListProjectMemberships(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	projectGID := vars["project_gid"]
	if projectGID == "" {
		h.writeError(w, http.StatusBadRequest, "Project GID is required", "Provide a valid project GID in the URL path", "missing_project_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	memberships, nextCursor, err := h.projectService.ListProjectMemberships(ctx, projectGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"data": memberships,
	}
	if nextCursor != "" {
		response["next_page"] = h.buildNextPage(r, nextCursor, limit)
	} else {
		response["next_page"] = nil
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ListProjectStatusUpdates handles GET /projects/{project_gid}/status_updates
func (h *ProjectHandler) ListProjectStatusUpdates(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	projectGID := vars["project_gid"]
	if projectGID == "" {
		h.writeError(w, http.StatusBadRequest, "Project GID is required", "Provide a valid project GID in the URL path", "missing_project_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	statuses, nextCursor, err := h.projectService.ListStatusUpdates(ctx, projectGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"data": statuses,
	}
	if nextCursor != "" {
		response["next_page"] = h.buildNextPage(r, nextCursor, limit)
	} else {
		response["next_page"] = nil
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// parseLimit parses the limit query parameter.
func (h *ProjectHandler) parseLimit(r *http.Request) int {
	limitStr := r.URL.Query().Get("limit")
	limit := 50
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

// buildNextPage builds the next_page object for pagination.
func (h *ProjectHandler) buildNextPage(r *http.Request, nextCursor string, limit int) map[string]interface{} {
	return map[string]interface{}{
		"offset": nextCursor,
		"path":   r.URL.Path,
		"uri":    r.URL.Path + "?offset=" + nextCursor + "&limit=" + strconv.Itoa(limit),
	}
}
