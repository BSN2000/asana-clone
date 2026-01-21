// Package models provides data models for the application.
package models

import "time"

// UserResponse represents the full user response from Asana API.
type UserResponse struct {
	GID          string            `json:"gid"`           // Globally unique identifier of the user
	ResourceType string            `json:"resource_type"` // The type of resource (always "user")
	Name         string            `json:"name"`          // The user's name
	Email        string            `json:"email"`         // The user's email address
	Photo        *UserPhoto        `json:"photo,omitempty"` // The user's photo
	Workspaces   []WorkspaceCompact `json:"workspaces,omitempty"` // Workspaces the user may access
	CreatedAt    time.Time         `json:"created_at"`    // The time at which this resource was created
	ModifiedAt   time.Time         `json:"modified_at"`   // The time at which this resource was last modified
}

// UserPhoto represents a user's photo.
type UserPhoto struct {
	Image21x21 string `json:"image_21x21,omitempty"` // 21x21 profile picture
	Image27x27 string `json:"image_27x27,omitempty"` // 27x27 profile picture
	Image36x36 string `json:"image_36x36,omitempty"` // 36x36 profile picture
	Image60x60 string `json:"image_60x60,omitempty"` // 60x60 profile picture
	Image128x128 string `json:"image_128x128,omitempty"` // 128x128 profile picture
}

// UserRequest represents a user creation/update request.
type UserRequest struct {
	Name  string     `json:"name,omitempty"`  // The user's name
	Email string     `json:"email,omitempty"` // The user's email address
	Photo *UserPhoto `json:"photo,omitempty"` // The user's photo
}

// UsersResponse represents a paginated list of users.
type UsersResponse struct {
	Data []*UserResponse `json:"data"`           // List of users
	Next string          `json:"next,omitempty"` // Next page cursor
}