// Package models provides data models for the application.
package models

import "time"

// ProjectResponse represents the full project response from Asana API.
type ProjectResponse struct {
	GID          string `json:"gid"`           // Globally unique identifier of the project
	ResourceType string `json:"resource_type"` // The type of resource (always "project")
	Name         string `json:"name"`          // Name of the project
	Owner        *UserCompact `json:"owner,omitempty"` // The user who owns the project
	CurrentStatus *ProjectStatus `json:"current_status,omitempty"` // The current status of the project
	DueDate      *time.Time     `json:"due_date,omitempty"` // The due date of the project
	StartOn      *time.Time     `json:"start_on,omitempty"` // The start date of the project
	CreatedAt    time.Time      `json:"created_at"` // The time at which this resource was created
	ModifiedAt   time.Time      `json:"modified_at"` // The time at which this resource was last modified
	Archived     bool           `json:"archived"` // True if the project is archived
	Public       bool           `json:"public"`  // True if the project is public to the organization
	Notes        string         `json:"notes,omitempty"` // Free-form textual information associated with the project
	HTMLNotes    string         `json:"html_notes,omitempty"` // The notes of the text with formatting as HTML
	Color        string         `json:"color,omitempty"` // The color of the project
	Workspace    *WorkspaceCompact `json:"workspace"` // The workspace containing the project
	Followers    []*UserCompact `json:"followers,omitempty"` // Array of users following this project
	Tags         []*TagCompact  `json:"tags,omitempty"` // Array of tags associated with this project
	CustomFields []*CustomFieldResponse `json:"custom_fields,omitempty"` // Array of custom field values applied to the project
	Icon         string `json:"icon,omitempty"` // The icon of the project
	PermalinkURL string `json:"permalink_url,omitempty"` // A url that points directly to the object within Asana
	Team         *TeamCompact `json:"team,omitempty"` // The team that owns the project
	Layout       string `json:"layout,omitempty"` // The layout of the project
	DefaultView  string `json:"default_view,omitempty"` // The default view of the project
}

// ProjectStatus represents the status of a project.
type ProjectStatus struct {
	Color    string `json:"color"`    // The color associated with the status
	Text     string `json:"text"`     // The text associated with the status
	Author   *UserCompact `json:"author"` // The user who set the status
	CreatedAt time.Time   `json:"created_at"` // The time at which this project status was created
	CreatedBy *UserCompact `json:"created_by"` // The user who created the status update
	ModifiedAt time.Time   `json:"modified_at"` // The time at which this project status was last modified
}

// TeamCompact represents a compact team object in Asana.
type TeamCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the team
	ResourceType string `json:"resource_type"` // The type of resource (always "team")
	Name         string `json:"name"`          // The name of the team
}

// ProjectRequest represents a project creation/update request.
type ProjectRequest struct {
	Name         string    `json:"name,omitempty"`          // Name of the project (required)
	Notes        string    `json:"notes,omitempty"`         // Free-form textual information
	Workspace    string    `json:"workspace,omitempty"`    // The workspace or organization to create the project in (required)
	Team         string    `json:"team,omitempty"`          // The team that owns the project
	Color        string    `json:"color,omitempty"`         // The color of the project
	DefaultView  string    `json:"default_view,omitempty"`  // The default view of the project
	Layout       string    `json:"layout,omitempty"`        // The layout of the project
	Owner        string    `json:"owner,omitempty"`         // The user ID of the project owner
	DueDate      *time.Time `json:"due_date,omitempty"`     // The due date of the project
	StartOn      *time.Time `json:"start_on,omitempty"`     // The start date of the project
	Public       *bool     `json:"public,omitempty"`        // True if the project is public to the organization
	Followers    []string  `json:"followers,omitempty"`     // Array of user IDs to add as followers
	Tags         []string  `json:"tags,omitempty"`          // Array of tag IDs to associate with the project
}

// ProjectsResponse represents a paginated list of projects.
type ProjectsResponse struct {
	Data []*ProjectResponse `json:"data"`           // List of projects
	Next string             `json:"next,omitempty"` // Next page cursor
}