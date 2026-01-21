// Package handler provides HTTP request handlers for the application.
package handler

import (
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// RegisterTagRoutes registers all tag-related routes.
func RegisterTagRoutes(router *mux.Router, tagService *service.TagService) {
	tagHandler := NewTagHandler(tagService)

	// Tag endpoints - matching Asana API exactly
	api := router.PathPrefix("").Subrouter()

	// POST /tags - Create a new tag
	api.HandleFunc("/tags", tagHandler.CreateTag).Methods("POST")

	// GET /tags - List tags for a workspace
	api.HandleFunc("/tags", tagHandler.ListTags).Methods("GET").Queries("workspace", "{workspace}")

	// GET /tags/{tag_gid} - Get a specific tag
	api.HandleFunc("/tags/{tag_gid}", tagHandler.GetTag).Methods("GET")

	// PUT /tags/{tag_gid} - Update a tag
	api.HandleFunc("/tags/{tag_gid}", tagHandler.UpdateTag).Methods("PUT")

	// DELETE /tags/{tag_gid} - Delete a tag
	api.HandleFunc("/tags/{tag_gid}", tagHandler.DeleteTag).Methods("DELETE")
}