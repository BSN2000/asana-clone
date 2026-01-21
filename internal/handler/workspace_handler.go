// Package handler provides HTTP request handlers for the application.
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"asana-api/internal/models"
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// WorkspaceHandler handles HTTP requests for workspace operations.
type WorkspaceHandler struct {
	workspaceService *service.WorkspaceService
}

// NewWorkspaceHandler creates a new workspace handler with dependency injection.
func NewWorkspaceHandler(workspaceService *service.WorkspaceService) *WorkspaceHandler {
	return &WorkspaceHandler{
		workspaceService: workspaceService,
	}
}

// CreateWorkspace handles POST /workspaces - creates a new workspace.
func (h *WorkspaceHandler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Support wrapped {"data": {...}} request body
	var wrapper struct {
		Data models.WorkspaceRequest `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}
	req := wrapper.Data

	// Generate a proper GID (replace spaces with underscores)
	gid := strings.ReplaceAll(req.Name, " ", "_") + "_workspace"

	// Convert request to response model
	workspace := &models.WorkspaceResponse{
		GID:          gid,
		ResourceType: "workspace",
		Name:         req.Name,
		EmailDomains: req.EmailDomains,
	}

	if req.IsOrganization != nil {
		workspace.IsOrganization = *req.IsOrganization
	}

	if err := h.workspaceService.CreateWorkspace(ctx, workspace); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, workspace)
}

// GetWorkspace handles GET /workspaces/{workspace_gid} - retrieves a workspace by ID.
func (h *WorkspaceHandler) GetWorkspace(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["workspace_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid workspace GID", "Workspace GID is required in the URL path", "invalid_gid")
		return
	}

	workspace, err := h.workspaceService.GetWorkspaceByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, workspace)
}

// ListWorkspaces handles GET /workspaces - lists workspaces with pagination.
func (h *WorkspaceHandler) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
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

	workspaces, nextCursor, err := h.workspaceService.ListWorkspaces(ctx, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := models.WorkspacesResponse{
		Data: workspaces,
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

// UpdateWorkspace handles PUT /workspaces/{workspace_gid} - updates an existing workspace.
func (h *WorkspaceHandler) UpdateWorkspace(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["workspace_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid workspace GID", "Workspace GID is required in the URL path", "invalid_gid")
		return
	}

	// Support wrapped {"data": {...}} request body
	var wrapper struct {
		Data models.WorkspaceRequest `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}
	req := wrapper.Data

	// Get existing workspace
	existing, err := h.workspaceService.GetWorkspaceByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Update fields from request
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.IsOrganization != nil {
		existing.IsOrganization = *req.IsOrganization
	}
	if len(req.EmailDomains) > 0 {
		existing.EmailDomains = req.EmailDomains
	}

	if err := h.workspaceService.UpdateWorkspace(ctx, existing); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return the updated workspace
	updatedWorkspace, err := h.workspaceService.GetWorkspaceByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, updatedWorkspace)
}

// DeleteWorkspace handles DELETE /workspaces/{workspace_gid} - deletes a workspace.
func (h *WorkspaceHandler) DeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["workspace_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid workspace GID", "Workspace GID is required in the URL path", "invalid_gid")
		return
	}

	if err := h.workspaceService.DeleteWorkspace(ctx, gid); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return empty data on successful deletion
	h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

// writeSuccess writes a successful JSON response.
func (h *WorkspaceHandler) writeSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	WriteSuccess(w, statusCode, data)
}

// writeError writes an error JSON response.
func (h *WorkspaceHandler) writeError(w http.ResponseWriter, statusCode int, message, help, phrase string) {
	WriteError(w, statusCode, message, help, phrase)
}

// handleServiceError handles errors from the service layer and converts them to appropriate HTTP responses.
func (h *WorkspaceHandler) handleServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	errMsg := err.Error()

	// Check for specific error patterns
	if strings.Contains(errMsg, "not found") {
		h.writeError(w, http.StatusNotFound, "Workspace not found", "The requested workspace does not exist", "workspace_not_found")
		return
	}

	if strings.Contains(errMsg, "validation failed") || strings.Contains(errMsg, "required") || strings.Contains(errMsg, "invalid") {
		h.writeError(w, http.StatusBadRequest, errMsg, "Please check your input data", "validation_error")
		return
	}

	// Default to internal server error for unexpected errors
	h.writeError(w, http.StatusInternalServerError, "Internal server error", "An unexpected error occurred", "internal_error")
}

// ListWorkspaceProjects handles GET /workspaces/{workspace_gid}/projects
func (h *WorkspaceHandler) ListWorkspaceProjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	workspaceGID := vars["workspace_gid"]
	if workspaceGID == "" {
		h.writeError(w, http.StatusBadRequest, "Workspace GID is required", "Provide a valid workspace GID in the URL path", "missing_workspace_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	projects, nextCursor, err := h.workspaceService.ListProjects(ctx, workspaceGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"data": projects,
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

// ListWorkspaceUsers handles GET /workspaces/{workspace_gid}/users
func (h *WorkspaceHandler) ListWorkspaceUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	workspaceGID := vars["workspace_gid"]
	if workspaceGID == "" {
		h.writeError(w, http.StatusBadRequest, "Workspace GID is required", "Provide a valid workspace GID in the URL path", "missing_workspace_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	users, nextCursor, err := h.workspaceService.ListUsers(ctx, workspaceGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"data": users,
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

// AddUserToWorkspace handles POST /workspaces/{workspace_gid}/addUser
func (h *WorkspaceHandler) AddUserToWorkspace(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	workspaceGID := vars["workspace_gid"]
	if workspaceGID == "" {
		h.writeError(w, http.StatusBadRequest, "Workspace GID is required", "Provide a valid workspace GID in the URL path", "missing_workspace_gid")
		return
	}

	var req struct {
		Data struct {
			User string `json:"user"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	if req.Data.User == "" {
		h.writeError(w, http.StatusBadRequest, "User GID is required in data.user", "Provide a valid user GID", "missing_user_gid")
		return
	}

	if err := h.workspaceService.AddUser(ctx, workspaceGID, req.Data.User); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return the workspace membership
	response := map[string]interface{}{
		"data": map[string]interface{}{
			"gid":           workspaceGID + "_" + req.Data.User,
			"resource_type": "workspace_membership",
			"user": map[string]interface{}{
				"gid":           req.Data.User,
				"resource_type": "user",
			},
			"workspace": map[string]interface{}{
				"gid":           workspaceGID,
				"resource_type": "workspace",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// RemoveUserFromWorkspace handles POST /workspaces/{workspace_gid}/removeUser
func (h *WorkspaceHandler) RemoveUserFromWorkspace(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	workspaceGID := vars["workspace_gid"]
	if workspaceGID == "" {
		h.writeError(w, http.StatusBadRequest, "Workspace GID is required", "Provide a valid workspace GID in the URL path", "missing_workspace_gid")
		return
	}

	var req struct {
		Data struct {
			User string `json:"user"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	if req.Data.User == "" {
		h.writeError(w, http.StatusBadRequest, "User GID is required in data.user", "Provide a valid user GID", "missing_user_gid")
		return
	}

	if err := h.workspaceService.RemoveUser(ctx, workspaceGID, req.Data.User); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

// ListWorkspaceCustomFields handles GET /workspaces/{workspace_gid}/custom_fields
func (h *WorkspaceHandler) ListWorkspaceCustomFields(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	workspaceGID := vars["workspace_gid"]
	if workspaceGID == "" {
		h.writeError(w, http.StatusBadRequest, "Workspace GID is required", "Provide a valid workspace GID in the URL path", "missing_workspace_gid")
		return
	}

	cursor := r.URL.Query().Get("offset")
	limit := h.parseLimit(r)

	customFields, nextCursor, err := h.workspaceService.ListCustomFields(ctx, workspaceGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"data": customFields,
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
func (h *WorkspaceHandler) parseLimit(r *http.Request) int {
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
func (h *WorkspaceHandler) buildNextPage(r *http.Request, nextCursor string, limit int) map[string]interface{} {
	return map[string]interface{}{
		"offset": nextCursor,
		"path":   r.URL.Path,
		"uri":    r.URL.Path + "?offset=" + nextCursor + "&limit=" + strconv.Itoa(limit),
	}
}
