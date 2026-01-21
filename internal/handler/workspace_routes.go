// Package handler provides HTTP request handlers for the application.
package handler

import (
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// RegisterWorkspaceRoutes registers all workspace-related routes.
func RegisterWorkspaceRoutes(router *mux.Router, workspaceService *service.WorkspaceService) {
	workspaceHandler := NewWorkspaceHandler(workspaceService)

	// Workspace endpoints - matching Asana API exactly
	api := router.PathPrefix("").Subrouter()

	// POST /workspaces - Create a new workspace
	api.HandleFunc("/workspaces", workspaceHandler.CreateWorkspace).Methods("POST")

	// GET /workspaces - List workspaces with pagination
	api.HandleFunc("/workspaces", workspaceHandler.ListWorkspaces).Methods("GET")

	// GET /workspaces/{workspace_gid} - Get a specific workspace
	api.HandleFunc("/workspaces/{workspace_gid}", workspaceHandler.GetWorkspace).Methods("GET")

	// PUT /workspaces/{workspace_gid} - Update a workspace
	api.HandleFunc("/workspaces/{workspace_gid}", workspaceHandler.UpdateWorkspace).Methods("PUT")

	// DELETE /workspaces/{workspace_gid} - Delete a workspace
	api.HandleFunc("/workspaces/{workspace_gid}", workspaceHandler.DeleteWorkspace).Methods("DELETE")

	// GET /workspaces/{workspace_gid}/projects - List projects in workspace
	api.HandleFunc("/workspaces/{workspace_gid}/projects", workspaceHandler.ListWorkspaceProjects).Methods("GET")

	// GET /workspaces/{workspace_gid}/users - List users in workspace
	api.HandleFunc("/workspaces/{workspace_gid}/users", workspaceHandler.ListWorkspaceUsers).Methods("GET")

	// POST /workspaces/{workspace_gid}/addUser - Add user to workspace
	api.HandleFunc("/workspaces/{workspace_gid}/addUser", workspaceHandler.AddUserToWorkspace).Methods("POST")

	// POST /workspaces/{workspace_gid}/removeUser - Remove user from workspace
	api.HandleFunc("/workspaces/{workspace_gid}/removeUser", workspaceHandler.RemoveUserFromWorkspace).Methods("POST")

	// GET /workspaces/{workspace_gid}/custom_fields - List custom fields in workspace
	api.HandleFunc("/workspaces/{workspace_gid}/custom_fields", workspaceHandler.ListWorkspaceCustomFields).Methods("GET")
}
