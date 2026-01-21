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

// SectionHandler handles HTTP requests for section operations.
type SectionHandler struct {
	sectionService *service.SectionService
}

// NewSectionHandler creates a new section handler with dependency injection.
func NewSectionHandler(sectionService *service.SectionService) *SectionHandler {
	return &SectionHandler{
		sectionService: sectionService,
	}
}

// CreateSection handles POST /sections - creates a new section.
func (h *SectionHandler) CreateSection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		Name         string  `json:"name"`
		Project      string  `json:"project"`
		InsertBefore *string `json:"insert_before,omitempty"`
		InsertAfter  *string `json:"insert_after,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	// Generate a proper GID (replace spaces with underscores)
	gid := strings.ReplaceAll(req.Name, " ", "_") + "_section"

	// Convert request to response model
	section := &models.SectionResponse{
		GID:          gid,
		ResourceType: "section",
		Name:         req.Name,
		Project: &models.ProjectCompact{
			GID: req.Project,
		},
	}

	if err := h.sectionService.CreateSection(ctx, section); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, section)
}

// GetSection handles GET /sections/{section_gid} - retrieves a section by ID.
func (h *SectionHandler) GetSection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["section_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid section GID", "Section GID is required in the URL path", "invalid_gid")
		return
	}

	section, err := h.sectionService.GetSectionByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, section)
}

// ListSections handles GET /sections - lists sections for a project.
func (h *SectionHandler) ListSections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	projectGID := r.URL.Query().Get("project")
	cursor := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")

	if projectGID == "" {
		h.writeError(w, http.StatusBadRequest, "Project parameter required", "Provide project query parameter", "missing_project")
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

	sections, nextCursor, err := h.sectionService.ListSections(ctx, projectGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := struct {
		Data []*models.SectionResponse `json:"data"`
		Next string                    `json:"next,omitempty"`
	}{
		Data: sections,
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

// UpdateSection handles PUT /sections/{section_gid} - updates an existing section.
func (h *SectionHandler) UpdateSection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["section_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid section GID", "Section GID is required in the URL path", "invalid_gid")
		return
	}

	var req struct {
		Name string `json:"name,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	// Get existing section
	existing, err := h.sectionService.GetSectionByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Update fields from request
	if req.Name != "" {
		existing.Name = req.Name
	}

	if err := h.sectionService.UpdateSection(ctx, existing); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return the updated section
	updatedSection, err := h.sectionService.GetSectionByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, updatedSection)
}

// DeleteSection handles DELETE /sections/{section_gid} - deletes a section.
func (h *SectionHandler) DeleteSection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["section_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid section GID", "Section GID is required in the URL path", "invalid_gid")
		return
	}

	if err := h.sectionService.DeleteSection(ctx, gid); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return empty data on successful deletion
	h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

// writeSuccess writes a successful JSON response.
func (h *SectionHandler) writeSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	WriteSuccess(w, statusCode, data)
}

// writeError writes an error JSON response.
func (h *SectionHandler) writeError(w http.ResponseWriter, statusCode int, message, help, phrase string) {
	WriteError(w, statusCode, message, help, phrase)
}

// handleServiceError handles errors from the service layer and converts them to appropriate HTTP responses.
func (h *SectionHandler) handleServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	errMsg := err.Error()

	// Check for specific error patterns
	if strings.Contains(errMsg, "not found") {
		h.writeError(w, http.StatusNotFound, "Section not found", "The requested section does not exist", "section_not_found")
		return
	}

	if strings.Contains(errMsg, "validation failed") || strings.Contains(errMsg, "required") || strings.Contains(errMsg, "invalid") {
		h.writeError(w, http.StatusBadRequest, errMsg, "Please check your input data", "validation_error")
		return
	}

	// Default to internal server error for unexpected errors
	h.writeError(w, http.StatusInternalServerError, "Internal server error", "An unexpected error occurred", "internal_error")
}
