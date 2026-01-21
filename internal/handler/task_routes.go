// Package handler provides HTTP request handlers for the application.
package handler

import (
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// RegisterTaskRoutes registers all task-related routes.
func RegisterTaskRoutes(router *mux.Router, taskService *service.TaskService) {
	taskHandler := NewTaskHandler(taskService)

	// Task endpoints - matching Asana API exactly
	api := router.PathPrefix("").Subrouter()

	// ==================== CORE TASK CRUD ====================
	// POST /tasks - Create a new task
	api.HandleFunc("/tasks", taskHandler.CreateTask).Methods("POST")

	// GET /tasks - List tasks with pagination and filtering
	api.HandleFunc("/tasks", taskHandler.ListTasks).Methods("GET")

	// GET /tasks/{task_gid} - Get a specific task
	api.HandleFunc("/tasks/{task_gid}", taskHandler.GetTask).Methods("GET")

	// PUT /tasks/{task_gid} - Update a task
	api.HandleFunc("/tasks/{task_gid}", taskHandler.UpdateTask).Methods("PUT")

	// DELETE /tasks/{task_gid} - Delete a task
	api.HandleFunc("/tasks/{task_gid}", taskHandler.DeleteTask).Methods("DELETE")

	// ==================== TASKS BY PARENT RESOURCE ====================
	// GET /projects/{project_gid}/tasks - Get tasks for a project
	api.HandleFunc("/projects/{project_gid}/tasks", taskHandler.GetTasksForProject).Methods("GET")

	// GET /sections/{section_gid}/tasks - Get tasks for a section
	api.HandleFunc("/sections/{section_gid}/tasks", taskHandler.GetTasksForSection).Methods("GET")

	// GET /tags/{tag_gid}/tasks - Get tasks for a tag
	api.HandleFunc("/tags/{tag_gid}/tasks", taskHandler.GetTasksForTag).Methods("GET")

	// GET /user_task_lists/{user_task_list_gid}/tasks - Get tasks for a user task list
	api.HandleFunc("/user_task_lists/{user_task_list_gid}/tasks", taskHandler.GetTasksForUserTaskList).Methods("GET")

	// ==================== WORKSPACE TASK OPERATIONS ====================
	// GET /workspaces/{workspace_gid}/tasks/custom_id/{custom_id} - Get task by custom ID
	api.HandleFunc("/workspaces/{workspace_gid}/tasks/custom_id/{custom_id}", taskHandler.GetTaskByCustomID).Methods("GET")

	// GET /workspaces/{workspace_gid}/tasks/search - Search tasks in workspace
	api.HandleFunc("/workspaces/{workspace_gid}/tasks/search", taskHandler.SearchTasks).Methods("GET")

	// ==================== SUBTASKS ====================
	// GET /tasks/{task_gid}/subtasks - Get subtasks of a task
	api.HandleFunc("/tasks/{task_gid}/subtasks", taskHandler.GetSubtasks).Methods("GET")

	// POST /tasks/{task_gid}/subtasks - Create a subtask
	api.HandleFunc("/tasks/{task_gid}/subtasks", taskHandler.CreateSubtask).Methods("POST")

	// ==================== DEPENDENCIES ====================
	// GET /tasks/{task_gid}/dependencies - Get dependencies of a task
	api.HandleFunc("/tasks/{task_gid}/dependencies", taskHandler.GetDependencies).Methods("GET")

	// GET /tasks/{task_gid}/dependents - Get dependents of a task
	api.HandleFunc("/tasks/{task_gid}/dependents", taskHandler.GetDependents).Methods("GET")

	// POST /tasks/{task_gid}/addDependencies - Add dependencies to a task
	api.HandleFunc("/tasks/{task_gid}/addDependencies", taskHandler.AddDependencies).Methods("POST")

	// POST /tasks/{task_gid}/removeDependencies - Remove dependencies from a task
	api.HandleFunc("/tasks/{task_gid}/removeDependencies", taskHandler.RemoveDependencies).Methods("POST")

	// ==================== TASK ACTIONS ====================
	// POST /tasks/{task_gid}/setParent - Set parent of a task (make it a subtask)
	api.HandleFunc("/tasks/{task_gid}/setParent", taskHandler.SetParent).Methods("POST")

	// POST /tasks/{task_gid}/duplicate - Duplicate a task
	api.HandleFunc("/tasks/{task_gid}/duplicate", taskHandler.DuplicateTask).Methods("POST")

	// ==================== TASK PROJECTS ====================
	// GET /tasks/{task_gid}/projects - Get projects a task belongs to
	api.HandleFunc("/tasks/{task_gid}/projects", taskHandler.GetTaskProjects).Methods("GET")
}
