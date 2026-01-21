// Package models provides data models for the application.
package models

import "time"

// SectionResponse represents the full section response from Asana API.
type SectionResponse struct {
	GID          string             `json:"gid"`           // Globally unique identifier of the section
	ResourceType string             `json:"resource_type"` // The type of resource (always "section")
	Name         string             `json:"name"`          // Name of the section
	CreatedAt    time.Time          `json:"created_at"`    // The time at which this resource was created
	ModifiedAt   time.Time          `json:"modified_at"`   // The time at which this resource was last modified
	Project      *ProjectCompact    `json:"project"`       // The project this section belongs to
}

// SectionRequest represents a section creation/update request.
type SectionRequest struct {
	Name     string `json:"name"`                // Name of the section (required)
	Project  string `json:"project"`             // The project to add the section to (required)
	InsertBefore *string `json:"insert_before,omitempty"` // Insert before this section
	InsertAfter  *string `json:"insert_after,omitempty"`  // Insert after this section
}

// SectionsResponse represents a paginated list of sections.
type SectionsResponse struct {
	Data []*SectionResponse `json:"data"`           // List of sections
	Next string             `json:"next,omitempty"` // Next page cursor
}