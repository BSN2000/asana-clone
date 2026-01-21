// Package handler provides HTTP request handlers for the application.
package handler

import (
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// RegisterProjectRoutes registers all project-related routes.
func RegisterProjectRoutes(router *mux.Router, projectService *service.ProjectService) {
	projectHandler := NewProjectHandler(projectService)

	// Project endpoints - matching Asana API exactly
	api := router.PathPrefix("").Subrouter()

	// POST /projects - Create a new project
	api.HandleFunc("/projects", projectHandler.CreateProject).Methods("POST")

	// GET /projects - List projects with pagination and filtering
	api.HandleFunc("/projects", projectHandler.ListProjects).Methods("GET")

	// GET /projects/{project_gid} - Get a specific project
	api.HandleFunc("/projects/{project_gid}", projectHandler.GetProject).Methods("GET")

	// PUT /projects/{project_gid} - Update a project
	api.HandleFunc("/projects/{project_gid}", projectHandler.UpdateProject).Methods("PUT")

	// DELETE /projects/{project_gid} - Delete a project
	api.HandleFunc("/projects/{project_gid}", projectHandler.DeleteProject).Methods("DELETE")

	// POST /projects/{project_gid}/addTask - Add task to project
	api.HandleFunc("/projects/{project_gid}/addTask", projectHandler.AddTaskToProject).Methods("POST")

	// POST /projects/{project_gid}/removeTask - Remove task from project
	api.HandleFunc("/projects/{project_gid}/removeTask", projectHandler.RemoveTaskFromProject).Methods("POST")

	// GET /projects/{project_gid}/sections - List sections in project
	api.HandleFunc("/projects/{project_gid}/sections", projectHandler.ListProjectSections).Methods("GET")

	// POST /projects/{project_gid}/sections - Create section in project
	api.HandleFunc("/projects/{project_gid}/sections", projectHandler.CreateProjectSection).Methods("POST")

	// GET /projects/{project_gid}/project_memberships - List project memberships
	api.HandleFunc("/projects/{project_gid}/project_memberships", projectHandler.ListProjectMemberships).Methods("GET")

	// GET /projects/{project_gid}/status_updates - List project status updates
	api.HandleFunc("/projects/{project_gid}/status_updates", projectHandler.ListProjectStatusUpdates).Methods("GET")
}