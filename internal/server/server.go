// Package server provides HTTP server setup and routing for the Asana API service.
package server

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"asana-api/internal/handler"
	"asana-api/internal/repository"
	"asana-api/internal/service"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

// Server represents the HTTP server with all dependencies.
type Server struct {
	router           *mux.Router
	taskService      *service.TaskService
	projectService   *service.ProjectService
	userService      *service.UserService
	sectionService   *service.SectionService
	tagService       *service.TagService
	workspaceService *service.WorkspaceService
	port             string
	db               *sql.DB
}

// Config holds server configuration.
type Config struct {
	Port     string
	Database DatabaseConfig
}

// DatabaseConfig holds database connection configuration.
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// NewServer creates and configures a new HTTP server with all dependencies.
func NewServer(config Config) (*Server, error) {
	// Initialize database connection
	db, err := initDatabase(config.Database)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize repositories
	taskRepo := repository.NewTaskPostgresRepository(db)
	projectRepo := repository.NewProjectPostgresRepository(db)
	userRepo := repository.NewUserPostgresRepository(db)
	sectionRepo := repository.NewSectionPostgresRepository(db)
	tagRepo := repository.NewTagPostgresRepository(db)
	workspaceRepo := repository.NewWorkspacePostgresRepository(db)

	// Initialize services
	taskService := service.NewTaskService(taskRepo)
	projectService := service.NewProjectService(projectRepo)
	userService := service.NewUserService(userRepo)
	sectionService := service.NewSectionService(sectionRepo)
	tagService := service.NewTagService(tagRepo)
	workspaceService := service.NewWorkspaceService(workspaceRepo)

	// Initialize router
	router := mux.NewRouter()

	// Add middleware
	router.Use(loggingMiddleware)
	router.Use(contextMiddleware)
	router.Use(recoveryMiddleware)

	server := &Server{
		router:           router,
		taskService:      taskService,
		projectService:   projectService,
		userService:      userService,
		sectionService:   sectionService,
		tagService:       tagService,
		workspaceService: workspaceService,
		port:             config.Port,
		db:               db,
	}

	// Register routes
	server.registerRoutes()

	return server, nil
}

// Start starts the HTTP server.
func (s *Server) Start() error {
	log.Printf("Starting Asana API server on port %s", s.port)
	return http.ListenAndServe(":"+s.port, s.router)
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down server...")

	// Close database connection
	if err := s.db.Close(); err != nil {
		log.Printf("Error closing database connection: %v", err)
	}

	return nil
}

// registerRoutes sets up all API routes.
func (s *Server) registerRoutes() {
	// Register task routes
	handler.RegisterTaskRoutes(s.router, s.taskService)

	// Register project routes
	handler.RegisterProjectRoutes(s.router, s.projectService)

	// Register user routes
	handler.RegisterUserRoutes(s.router, s.userService)

	// Register section routes
	handler.RegisterSectionRoutes(s.router, s.sectionService)

	// Register tag routes
	handler.RegisterTagRoutes(s.router, s.tagService)

	// Register workspace routes
	handler.RegisterWorkspaceRoutes(s.router, s.workspaceService)

	// Health check endpoint
	s.router.HandleFunc("/health", s.healthCheck).Methods("GET")
}

// healthCheck handles health check requests.
func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status": "healthy", "timestamp": "%s"}`, time.Now().UTC().Format(time.RFC3339))
}

// initDatabase initializes the PostgreSQL database connection.
func initDatabase(config DatabaseConfig) (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL database")
	return db, nil
}

// loggingMiddleware logs HTTP requests and responses.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Call the next handler
		next.ServeHTTP(wrapped, r)

		// Log the request
		duration := time.Since(start)
		log.Printf(
			"%s %s %d %v %s",
			r.Method,
			r.RequestURI,
			wrapped.statusCode,
			duration,
			r.RemoteAddr,
		)
	})
}

// contextMiddleware adds context to requests.
func contextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		// Add any context values here if needed
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

// recoveryMiddleware recovers from panics and returns proper error responses.
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprintf(w, `{"errors": [{"message": "Internal server error", "phrase": "internal_error"}]}`)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// LoadConfigFromEnv loads server configuration from environment variables.
func LoadConfigFromEnv() Config {
	config := Config{
		Port: getEnv("PORT", "8080"),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvAsInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "asana_api"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
	}
	return config
}

// Helper functions for environment variable handling

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
