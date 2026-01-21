// Package models defines the data models for the application.
package models

import "time"

// AsanaResource represents a generic Asana resource with a globally unique identifier.
type AsanaResource struct {
	GID          string `json:"gid"`           // Globally unique identifier of the resource
	ResourceType string `json:"resource_type"` // The base type of this resource
}

// UserCompact represents a compact user object in Asana.
type UserCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the user
	ResourceType string `json:"resource_type"` // The type of resource (always "user")
	Name         string `json:"name"`          // The user's name
}

// ProjectCompact represents a compact project object in Asana.
type ProjectCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the project
	ResourceType string `json:"resource_type"` // The type of resource (always "project")
	Name         string `json:"name"`          // Name of the project
}

// WorkspaceCompact represents a compact workspace object in Asana.
type WorkspaceCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the workspace
	ResourceType string `json:"resource_type"` // The type of resource (always "workspace")
	Name         string `json:"name"`          // The name of the workspace
}

// TagCompact represents a compact tag object in Asana.
type TagCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the tag
	ResourceType string `json:"resource_type"` // The type of resource (always "tag")
	Name         string `json:"name"`          // Name of the tag
}

// SectionCompact represents a compact section object in Asana.
type SectionCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the section
	ResourceType string `json:"resource_type"` // The type of resource (always "section")
	Name         string `json:"name"`          // Name of the section
}

// CustomFieldCompact represents a compact custom field object in Asana.
type CustomFieldCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the custom field
	ResourceType string `json:"resource_type"` // The type of resource (always "custom_field")
	Name         string `json:"name"`          // Name of the custom field
	Type         string `json:"type"`          // The type of the custom field (text, enum, number, etc.)
}

// ProjectMembershipCompact represents a compact project membership object.
type ProjectMembershipCompact struct {
	GID          string          `json:"gid"`           // Globally unique identifier of the membership
	ResourceType string          `json:"resource_type"` // The type of resource (always "project_membership")
	User         *UserCompact    `json:"user"`          // The user in the membership
	Project      *ProjectCompact `json:"project"`       // The project in the membership
}

// ProjectStatusCompact represents a compact project status update object.
type ProjectStatusCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the status
	ResourceType string `json:"resource_type"` // The type of resource (always "project_status")
	Title        string `json:"title"`         // The title of the status update
}

// Like represents a user's like on a task.
type Like struct {
	GID  string       `json:"gid"`  // Globally unique identifier of the like
	User *UserCompact `json:"user"` // The user who liked the task
}

// TaskMembership represents a task's membership in a project and section.
type TaskMembership struct {
	Project *ProjectCompact `json:"project"` // The project this task belongs to
	Section *SectionCompact `json:"section"` // The section this task belongs to
}

// TaskExternal represents external metadata for a task.
type TaskExternal struct {
	GID  string `json:"gid"`  // External globally unique identifier
	Data string `json:"data"` // External data blob
}

// CustomFieldResponse represents a custom field value applied to a task.
type CustomFieldResponse struct {
	GID          string `json:"gid"`           // Globally unique identifier of the custom field
	ResourceType string `json:"resource_type"` // The type of resource (always "custom_field")
	Name         string `json:"name"`          // Name of the custom field
	Type         string `json:"type"`          // Type of the custom field
	// Additional fields like enum_value, text_value, etc. would be added based on type
}

// CustomTypeCompact represents a compact custom type object.
type CustomTypeCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the custom type
	ResourceType string `json:"resource_type"` // The type of resource (always "custom_type")
	Name         string `json:"name"`          // Name of the custom type
}

// CustomTypeStatusOptionCompact represents a compact custom type status option.
type CustomTypeStatusOptionCompact struct {
	GID          string `json:"gid"`           // Globally unique identifier of the status option
	ResourceType string `json:"resource_type"` // The type of resource
	Name         string `json:"name"`          // Name of the status option
}

// TaskCompact represents a compact task object (base task fields).
// Asana returns these 4 fields in list responses.
type TaskCompact struct {
	GID             string `json:"gid"`              // Globally unique identifier of the task
	ResourceType    string `json:"resource_type"`    // The type of resource (always "task")
	Name            string `json:"name"`             // Name of the task
	ResourceSubtype string `json:"resource_subtype"` // The subtype of this task (default_task, milestone, approval)
}

// Task represents the complete task entity from Asana API.
// Field names and JSON tags match Asana's exact response format.
type Task struct {
	// Base Asana resource fields
	GID          string `json:"gid"`           // Globally unique identifier of the task
	ResourceType string `json:"resource_type"` // The type of resource (always "task")

	// Basic task fields
	Name            string `json:"name"`             // Name of the task
	ResourceSubtype string `json:"resource_subtype"` // The subtype of this task (default_task, milestone, approval)

	// Assignment fields - Asana always returns these (null if not set)
	Assignee       *UserCompact `json:"assignee"`        // The user assigned to the task (null if unassigned)
	AssigneeStatus string       `json:"assignee_status"` // Scheduling status: upcoming, today, later, new, inbox

	// Completion fields
	Completed   bool       `json:"completed"`    // True if the task is completed
	CompletedAt *time.Time `json:"completed_at"` // Time when task was completed (null if not completed)

	// Timing fields - Asana always returns these (null if not set)
	CreatedAt  time.Time  `json:"created_at"`  // Time when task was created
	ModifiedAt time.Time  `json:"modified_at"` // Time when task was last modified
	DueAt      *time.Time `json:"due_at"`      // Due date and time (UTC), null if not set
	DueOn      *time.Time `json:"due_on"`      // Due date (localized), null if not set
	StartAt    *time.Time `json:"start_at"`    // Start date and time (UTC), null if not set
	StartOn    *time.Time `json:"start_on"`    // Start date (localized), null if not set

	// Content fields
	Notes     string `json:"notes"`      // Task description/notes (empty string if not set)
	HTMLNotes string `json:"html_notes"` // Task description with HTML formatting

	// Time tracking
	ActualTimeMinutes *float64 `json:"actual_time_minutes"` // Sum of time tracking entries (null or 0)

	// Relationships - Asana always returns arrays (empty [] if none)
	Parent      *TaskCompact      `json:"parent"`      // Parent task (null for top-level tasks)
	Workspace   *WorkspaceCompact `json:"workspace"`   // Workspace containing the task
	Projects    []*ProjectCompact `json:"projects"`    // Projects this task belongs to (always array)
	Tags        []*TagCompact     `json:"tags"`        // Tags associated with the task (always array)
	Followers   []*UserCompact    `json:"followers"`   // Users following this task (always array)
	Memberships []*TaskMembership `json:"memberships"` // Project and section memberships (always array)

	// Custom fields - always array
	CustomFields []*CustomFieldResponse `json:"custom_fields"` // Custom field values (always array)

	// Social features - Asana always returns these
	Liked     bool    `json:"liked"`      // True if current user liked the task
	Likes     []*Like `json:"likes"`      // Users who liked the task (always array)
	NumLikes  int     `json:"num_likes"`  // Number of likes
	Hearted   bool    `json:"hearted"`    // Deprecated: True if current user hearted the task
	Hearts    []*Like `json:"hearts"`     // Deprecated: Users who hearted the task (always array)
	NumHearts int     `json:"num_hearts"` // Deprecated: Number of hearts

	// Metadata
	PermalinkURL string `json:"permalink_url"` // Direct URL to the task

	// ==================== OPTIONAL FIELDS (omit if empty) ====================
	// These are only returned in certain contexts or when explicitly requested

	ApprovalStatus  string          `json:"approval_status,omitempty"`  // Approval status (only for approval tasks)
	AssignedBy      *UserCompact    `json:"assigned_by,omitempty"`      // The user who assigned the task
	AssigneeSection *SectionCompact `json:"assignee_section,omitempty"` // The assignee section for this task
	CompletedBy     *UserCompact    `json:"completed_by,omitempty"`     // User who completed the task
	CreatedBy       *UserCompact    `json:"created_by,omitempty"`       // The user who created the task

	// Dependencies - usually not in default response
	Dependencies []*AsanaResource `json:"dependencies,omitempty"` // Tasks this task depends on
	Dependents   []*AsanaResource `json:"dependents,omitempty"`   // Tasks that depend on this task

	// Custom types
	CustomType             *CustomTypeCompact             `json:"custom_type,omitempty"`               // Custom type of the task
	CustomTypeStatusOption *CustomTypeStatusOptionCompact `json:"custom_type_status_option,omitempty"` // Custom type status option

	// External data
	External *TaskExternal `json:"external,omitempty"` // External metadata

	// Metadata
	NumSubtasks           int  `json:"num_subtasks,omitempty"`             // Number of subtasks
	IsRenderedAsSeparator bool `json:"is_rendered_as_separator,omitempty"` // True if task is rendered as separator
}

// TaskRequest represents the request body for creating/updating a task (Asana API format).
// Fields use string GIDs instead of objects as per Asana API spec.
type TaskRequest struct {
	Name            string            `json:"name,omitempty"`             // Name of the task
	ResourceSubtype string            `json:"resource_subtype,omitempty"` // default_task, milestone, or approval
	ApprovalStatus  string            `json:"approval_status,omitempty"`  // Approval status
	Assignee        *string           `json:"assignee,omitempty"`         // GID of assignee (nullable)
	AssigneeSection *string           `json:"assignee_section,omitempty"` // GID of assignee section (nullable)
	Completed       *bool             `json:"completed,omitempty"`        // True if task is completed
	DueAt           *string           `json:"due_at,omitempty"`           // Due date-time in ISO 8601
	DueOn           *string           `json:"due_on,omitempty"`           // Due date YYYY-MM-DD
	StartAt         *string           `json:"start_at,omitempty"`         // Start date-time in ISO 8601
	StartOn         *string           `json:"start_on,omitempty"`         // Start date YYYY-MM-DD
	Notes           string            `json:"notes,omitempty"`            // Task description
	HTMLNotes       string            `json:"html_notes,omitempty"`       // HTML task description
	Liked           *bool             `json:"liked,omitempty"`            // Whether current user likes this
	Parent          *string           `json:"parent,omitempty"`           // GID of parent task (nullable)
	Workspace       string            `json:"workspace,omitempty"`        // GID of workspace (required for creation)
	Projects        []string          `json:"projects,omitempty"`         // Array of project GIDs (create-only)
	Tags            []string          `json:"tags,omitempty"`             // Array of tag GIDs (create-only)
	Followers       []string          `json:"followers,omitempty"`        // Array of user GIDs (create-only)
	CustomFields    map[string]string `json:"custom_fields,omitempty"`    // Custom field GID -> value mapping
	External        *TaskExternal     `json:"external,omitempty"`         // External data
}

// TaskRequestWrapper wraps task request in "data" field as per Asana API.
type TaskRequestWrapper struct {
	Data TaskRequest `json:"data"`
}

// NextPage represents pagination info as per Asana API spec.
type NextPage struct {
	Offset string `json:"offset"`          // Pagination offset token
	Path   string `json:"path"`            // Relative path with query params
	URI    string `json:"uri"`             // Full URI with query params
}

// TasksListResponse represents the response for listing tasks (Asana API format).
// Note: Asana always returns next_page field (null when no more pages).
type TasksListResponse struct {
	Data     []*TaskCompact `json:"data"`      // Array of compact tasks (never null, always array)
	NextPage *NextPage      `json:"next_page"` // Pagination info (null if no more pages, always present)
}

// TaskResponse represents a single task response wrapper.
type TaskResponse struct {
	Data *Task `json:"data"`
}
