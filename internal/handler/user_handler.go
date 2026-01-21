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

// UserHandler handles HTTP requests for user operations.
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler creates a new user handler with dependency injection.
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUser handles POST /users - creates a new user.
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	// Generate a proper GID (replace spaces with underscores)
	gid := strings.ReplaceAll(req.Name, " ", "_") + "_user"

	// Convert request to response model
	user := &models.UserResponse{
		GID:          gid,
		ResourceType: "user",
		Name:         req.Name,
		Email:        req.Email,
		Photo:        req.Photo,
	}

	if err := h.userService.CreateUser(ctx, user); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, user)
}

// GetUser handles GET /users/{user_gid} - retrieves a user by ID.
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["user_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid user GID", "User GID is required in the URL path", "invalid_gid")
		return
	}

	user, err := h.userService.GetUserByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, user)
}

// GetUserByEmail handles GET /users?email={email} - retrieves a user by email.
func (h *UserHandler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	email := r.URL.Query().Get("email")
	if email == "" {
		h.writeError(w, http.StatusBadRequest, "Email parameter required", "Provide email query parameter", "missing_email")
		return
	}

	user, err := h.userService.GetUserByEmail(ctx, email)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, user)
}

// ListUsers handles GET /users - lists users with pagination.
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	workspaceGID := r.URL.Query().Get("workspace")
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

	users, nextCursor, err := h.userService.ListUsers(ctx, workspaceGID, cursor, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := models.UsersResponse{
		Data: users,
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

// UpdateUser handles PUT /users/{user_gid} - updates an existing user.
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["user_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid user GID", "User GID is required in the URL path", "invalid_gid")
		return
	}

	var req models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", "Ensure the request body contains valid JSON", "invalid_request_body")
		return
	}

	// Get existing user
	existing, err := h.userService.GetUserByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Update fields from request
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Email != "" {
		existing.Email = req.Email
	}
	if req.Photo != nil {
		existing.Photo = req.Photo
	}

	if err := h.userService.UpdateUser(ctx, existing); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return the updated user
	updatedUser, err := h.userService.GetUserByID(ctx, gid)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, updatedUser)
}

// DeleteUser handles DELETE /users/{user_gid} - deletes a user.
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	gid, exists := vars["user_gid"]
	if !exists || gid == "" {
		h.writeError(w, http.StatusBadRequest, "Invalid user GID", "User GID is required in the URL path", "invalid_gid")
		return
	}

	if err := h.userService.DeleteUser(ctx, gid); err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return empty data on successful deletion
	h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

// writeSuccess writes a successful JSON response.
func (h *UserHandler) writeSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	WriteSuccess(w, statusCode, data)
}

// writeError writes an error JSON response.
func (h *UserHandler) writeError(w http.ResponseWriter, statusCode int, message, help, phrase string) {
	WriteError(w, statusCode, message, help, phrase)
}

// handleServiceError handles errors from the service layer and converts them to appropriate HTTP responses.
func (h *UserHandler) handleServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	errMsg := err.Error()

	// Check for specific error patterns
	if strings.Contains(errMsg, "not found") {
		h.writeError(w, http.StatusNotFound, "User not found", "The requested user does not exist", "user_not_found")
		return
	}

	if strings.Contains(errMsg, "validation failed") || strings.Contains(errMsg, "required") || strings.Contains(errMsg, "invalid") {
		h.writeError(w, http.StatusBadRequest, errMsg, "Please check your input data", "validation_error")
		return
	}

	// Default to internal server error for unexpected errors
	h.writeError(w, http.StatusInternalServerError, "Internal server error", "An unexpected error occurred", "internal_error")
}
