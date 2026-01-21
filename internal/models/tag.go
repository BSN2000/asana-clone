// Package models provides data models for the application.
package models

import "time"

// TagResponse represents the full tag response from Asana API.
type TagResponse struct {
	GID          string    `json:"gid"`           // Globally unique identifier of the tag
	ResourceType string    `json:"resource_type"` // The type of resource (always "tag")
	Name         string    `json:"name"`          // Name of the tag
	Color        string    `json:"color,omitempty"` // Color of the tag
	CreatedAt    time.Time `json:"created_at"`    // The time at which this resource was created
	ModifiedAt   time.Time `json:"modified_at"`   // The time at which this resource was last modified
	Followers    []*UserCompact `json:"followers,omitempty"` // Array of users following this tag
	Workspace    *WorkspaceCompact `json:"workspace"` // The workspace containing the tag
	Notes        string    `json:"notes,omitempty"` // Free-form textual information associated with the tag
}

// TagRequest represents a tag creation/update request.
type TagRequest struct {
	Name      string `json:"name"`                // Name of the tag (required)
	Workspace string `json:"workspace"`           // The workspace to add the tag to (required)
	Color     string `json:"color,omitempty"`     // Color of the tag
	Notes     string `json:"notes,omitempty"`     // Free-form textual information
	Followers []string `json:"followers,omitempty"` // Array of user GIDs to add as followers
}

// TagsResponse represents a paginated list of tags.
type TagsResponse struct {
	Data []*TagResponse `json:"data"`           // List of tags
	Next string         `json:"next,omitempty"` // Next page cursor
}