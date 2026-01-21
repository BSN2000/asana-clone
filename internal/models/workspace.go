// Package models provides data models for the application.
package models

import "time"

// WorkspaceResponse represents the full workspace response from Asana API.
type WorkspaceResponse struct {
	GID          string `json:"gid"`           // Globally unique identifier of the workspace
	ResourceType string `json:"resource_type"` // The type of resource (always "workspace")
	Name         string `json:"name"`          // The name of the workspace
	IsOrganization bool `json:"is_organization"` // Whether the workspace is an organization
	EmailDomains  []string `json:"email_domains,omitempty"` // The email domains for the workspace
	CreatedAt    time.Time `json:"created_at"` // The time at which this resource was created
	ModifiedAt   time.Time `json:"modified_at"` // The time at which this resource was last modified
}

// WorkspaceRequest represents a workspace creation/update request.
type WorkspaceRequest struct {
	Name           string   `json:"name,omitempty"`            // Name of the workspace (required)
	IsOrganization *bool    `json:"is_organization,omitempty"` // Whether the workspace is an organization
	EmailDomains   []string `json:"email_domains,omitempty"`   // Email domains for the workspace
}

// WorkspacesResponse represents a paginated list of workspaces.
type WorkspacesResponse struct {
	Data []*WorkspaceResponse `json:"data"`           // List of workspaces
	Next string               `json:"next,omitempty"` // Next page cursor
}