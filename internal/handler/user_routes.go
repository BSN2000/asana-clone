// Package handler provides HTTP request handlers for the application.
package handler

import (
	"asana-api/internal/service"

	"github.com/gorilla/mux"
)

// RegisterUserRoutes registers all user-related routes.
func RegisterUserRoutes(router *mux.Router, userService *service.UserService) {
	userHandler := NewUserHandler(userService)

	// User endpoints - matching Asana API exactly
	api := router.PathPrefix("").Subrouter()

	// POST /users - Create a new user
	api.HandleFunc("/users", userHandler.CreateUser).Methods("POST")

	// GET /users - List users with pagination and filtering
	api.HandleFunc("/users", userHandler.ListUsers).Methods("GET")

	// GET /users?email={email} - Get user by email
	api.HandleFunc("/users", userHandler.GetUserByEmail).Methods("GET").Queries("email", "{email}")

	// GET /users/{user_gid} - Get a specific user
	api.HandleFunc("/users/{user_gid}", userHandler.GetUser).Methods("GET")

	// PUT /users/{user_gid} - Update a user
	api.HandleFunc("/users/{user_gid}", userHandler.UpdateUser).Methods("PUT")

	// DELETE /users/{user_gid} - Delete a user
	api.HandleFunc("/users/{user_gid}", userHandler.DeleteUser).Methods("DELETE")
}