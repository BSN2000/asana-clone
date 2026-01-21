// Package handler provides HTTP request handlers for the application.
package handler

import (
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// RegisterSectionRoutes registers all section-related routes.
func RegisterSectionRoutes(router *mux.Router, sectionService *service.SectionService) {
	sectionHandler := NewSectionHandler(sectionService)

	// Section endpoints - matching Asana API exactly
	api := router.PathPrefix("").Subrouter()

	// POST /sections - Create a new section
	api.HandleFunc("/sections", sectionHandler.CreateSection).Methods("POST")

	// GET /sections - List sections for a project (project param is required, validated in handler)
	api.HandleFunc("/sections", sectionHandler.ListSections).Methods("GET")

	// GET /sections/{section_gid} - Get a specific section
	api.HandleFunc("/sections/{section_gid}", sectionHandler.GetSection).Methods("GET")

	// PUT /sections/{section_gid} - Update a section
	api.HandleFunc("/sections/{section_gid}", sectionHandler.UpdateSection).Methods("PUT")

	// DELETE /sections/{section_gid} - Delete a section
	api.HandleFunc("/sections/{section_gid}", sectionHandler.DeleteSection).Methods("DELETE")
}