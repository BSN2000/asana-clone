// Package handler provides HTTP request handlers for the application.
package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"asana-api/internal/models"
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// TagHandler handles HTTP requests for tag operations.
type TagHandler struct {
	tagService *service.TagService
}

// NewTagHandler creates a new tag handler with dependency injection.
func NewTagHandler(tagService *service.TagService) *TagHandler {
	return &TagHandler{
		tagService: tagService,
	}
}

// CreateTag handles POST /tags - creates a new tag.
func (h *TagHandler) CreateTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req models.TagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	// Generate a proper GID (replace spaces with underscores)
	gid := strings.ReplaceAll(req.Name, " ", "_") + "_tag"

	// Convert request to response model
	tag := &models.TagResponse{
		GID:          gid,
		ResourceType: "tag",
		Name:         req.Name,
		Workspace: &models.WorkspaceCompact{
			GID: req.Workspace,
		},
		Color: req.Color,
		Notes: req.Notes,
	}

	// Convert follower GIDs to UserCompact objects
	if len(req.Followers) > 0 {
		tag.Followers = make([]*models.UserCompact, len(req.Followers))
		for i, gid := range req.Followers {
			tag.Followers[i] = &models.UserCompact{GID: gid}
		}
	}

	if err := h.tagService.CreateTag(ctx, tag); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, tag)
}

// GetTag handles GET /tags/{tag_gid} - retrieves a tag by ID.
func (h *TagHandler) GetTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["tag_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid tag GID", "Tag GID is required in the URL path", "invalid_gid")
		return
	}

	tag, err := h.tagService.GetTagByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, tag)
}

// ListTags handles GET /tags - lists tags for a workspace.
func (h *TagHandler) ListTags(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	workspaceGID := r.URL.Query().Get("workspace")
	cursor := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")

	if workspaceGID == "" {
		h.writeError(w, http.StatusBadRequest, "Workspace parameter required", "Provide workspace query parameter", "missing_workspace")
		return
	}

	limit := 50 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 100 {
				limit = 100 // max limit
			}
		}
	}

	tags, nextCursor, err := h.tagService.ListTags(ctx, workspaceGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := models.TagsResponse{
		Data: tags,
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

// UpdateTag handles PUT /tags/{tag_gid} - updates an existing tag.
func (h *TagHandler) UpdateTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["tag_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid tag GID", "Tag GID is required in the URL path", "invalid_gid")
		return
	}

	var req models.TagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	// Get existing tag
	existing, err := h.tagService.GetTagByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Update fields from request
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Color != "" {
		existing.Color = req.Color
	}
	if req.Notes != "" {
		existing.Notes = req.Notes
	}

	// Update followers if provided
	if len(req.Followers) > 0 {
		existing.Followers = make([]*models.UserCompact, len(req.Followers))
		for i, followerGID := range req.Followers {
			existing.Followers[i] = &models.UserCompact{GID: followerGID}
		}
	}

	if err := h.tagService.UpdateTag(ctx, existing); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return the updated tag
	updatedTag, err := h.tagService.GetTagByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, updatedTag)
}

// DeleteTag handles DELETE /tags/{tag_gid} - deletes a tag.
func (h *TagHandler) DeleteTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["tag_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid tag GID", "Tag GID is required in the URL path", "invalid_gid")
		return
	}

	if err := h.tagService.DeleteTag(ctx, gid); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return empty data on successful deletion
	h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

// writeSuccess writes a successful JSON response.
func (h *TagHandler) writeSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	WriteSuccess(w, statusCode, data)
}

// writeError writes an error JSON response.
func (h *TagHandler) writeError(w http.ResponseWriter, statusCode int, message, help, phrase string) {
	WriteError(w, statusCode, message, help, phrase)
}

// handleServiceError handles errors from the service layer and converts them to appropriate HTTP responses.
func (h *TagHandler) handleServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	errMsg := err.Error()

	// Check for specific error patterns
	if strings.Contains(errMsg, "not found") {
		h.writeError(w, http.StatusNotFound, "Tag not found", "The requested tag does not exist", "tag_not_found")
		return
	}

	if strings.Contains(errMsg, "validation failed") || strings.Contains(errMsg, "required") || strings.Contains(errMsg, "invalid") {
		h.writeError(w, http.StatusBadRequest, errMsg, "Please check your input data", "validation_error")
		return
	}

	// Log the actual error for debugging
	log.Printf("Tag service error: %v", err)

	// Default to internal server error for unexpected errors
	h.writeError(w, http.StatusInternalServerError, "Internal server error", "An unexpected error occurred", "internal_error")
}
