// Package models provides data models for the application.
package models

import "time"

// UserTaskList represents a user's task list ("My Tasks") in Asana.
// Each user has one user task list per workspace.
type UserTaskList struct {
	GID          string            `json:"gid"`            // Globally unique identifier
	ResourceType string            `json:"resource_type"`  // Always "user_task_list"
	Name         string            `json:"name,omitempty"` // Name of the user task list
	Owner        *UserCompact      `json:"owner"`          // The owner of this user task list
	Workspace    *WorkspaceCompact `json:"workspace"`      // The workspace this belongs to
	CreatedAt    time.Time         `json:"created_at"`     // When created
	ModifiedAt   time.Time         `json:"modified_at"`    // When last modified
}

// UserTaskListCompact represents a compact user task list object.
type UserTaskListCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier
	ResourceType string `json:"resource_type"` // Always "user_task_list"
	Name         string `json:"name"`          // Name of the user task list
}

// UserTaskListResponse wraps a single UserTaskList for API responses.
type UserTaskListResponse struct {
	Data *UserTaskList `json:"data"`
}
