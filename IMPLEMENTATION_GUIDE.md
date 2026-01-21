# Asana API Replica - Implementation Guide

> **Source of Truth** for building exact replica endpoints of the Asana API

---

## Table of Contents
1. [Architecture Overview](#1-architecture-overview)
2. [Directory Structure](#2-directory-structure)
3. [Adding a New Entity - Step by Step](#3-adding-a-new-entity---step-by-step)
4. [Code Templates](#4-code-templates)
5. [Request/Response Format](#5-requestresponse-format)
6. [Database Schema Conventions](#6-database-schema-conventions)
7. [Testing & Comparison](#7-testing--comparison)
8. [Common Patterns](#8-common-patterns)
9. [Checklist](#9-checklist)

---

## 1. Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           HTTP Request                                   │
│              POST /entities {"data": {"name": "...", ...}}              │
└─────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                          HANDLER LAYER                                   │
│  • Parse JSON with {"data": ...} wrapper                                │
│  • Extract URL parameters (gid from path)                               │
│  • Convert request DTO → Domain model                                   │
│  • Generate GID if not provided                                         │
│  • Return {"data": ...} or {"errors": [...]}                           │
└─────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                          SERVICE LAYER                                   │
│  • Business validation (required fields, GID format)                    │
│  • Set default values (resource_type, timestamps)                       │
│  • Orchestrate repository calls                                         │
│  • NO HTTP concerns, NO SQL                                             │
└─────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        REPOSITORY LAYER                                  │
│  • SQL queries (INSERT, SELECT, UPDATE, DELETE)                         │
│  • Handle NULL values with sql.NullString, sql.NullTime                 │
│  • Manage relationships (many-to-many joins)                            │
│  • Return domain models                                                  │
└─────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                          PostgreSQL                                      │
└─────────────────────────────────────────────────────────────────────────┘
```

### Key Principles
- **Layered Architecture**: Handler → Service → Repository → DB
- **Dependency Injection**: All dependencies passed via constructors
- **No Global State**: No package-level mutable variables
- **Context Propagation**: All methods accept `context.Context`
- **Explicit Error Handling**: No panics, return errors

---

## 2. Directory Structure

```
/internal
├── models/
│   └── {entity}.go           # Data structures + JSON tags
├── repository/
│   ├── {entity}_repository.go    # Interface definition
│   └── {entity}_postgres.go      # PostgreSQL implementation
├── service/
│   └── {entity}_service.go       # Business logic + validation
├── handler/
│   ├── {entity}_handler.go       # HTTP handlers
│   └── {entity}_routes.go        # Route registration
/migrations
└── 000001_initial_schema.up.sql  # Database schema + seed data
```

---

## 3. Adding a New Entity - Step by Step

### Step 1: Research Asana API
1. Open Asana OpenAPI spec: `asana_oas.yaml`
2. Find the entity definition under `components.schemas`
3. Find all endpoints under `paths` that use this entity
4. Note down:
   - All fields (required vs optional)
   - Field types
   - Relationships to other entities
   - Endpoint paths and methods

### Step 2: Create Model (`internal/models/{entity}.go`)

```go
// Package models defines the data models for the application.
package models

import "time"

// {Entity} represents the complete {entity} entity from Asana API.
type {Entity} struct {
    GID          string    `json:"gid"`
    ResourceType string    `json:"resource_type"`
    Name         string    `json:"name"`
    // Add all fields from Asana spec...
    CreatedAt    time.Time `json:"created_at"`
    ModifiedAt   time.Time `json:"modified_at"`
}

// {Entity}Compact represents a compact {entity} object (for lists/relationships).
type {Entity}Compact struct {
    GID          string `json:"gid"`
    ResourceType string `json:"resource_type"`
    Name         string `json:"name"`
}

// {Entity}Request represents the request body for create/update.
type {Entity}Request struct {
    Name      string  `json:"name,omitempty"`
    // Add fields that can be set via API...
}

// {Entity}Response wraps the response with pagination.
type {Entity}sResponse struct {
    Data     []*{Entity} `json:"data"`
    NextPage interface{} `json:"next_page,omitempty"`
}
```

### Step 3: Create Repository Interface (`internal/repository/{entity}_repository.go`)

```go
// Package repository provides data access layer for the application.
package repository

import (
    "context"
    "asana-api/internal/models"
)

// {Entity}Repository defines the interface for {entity} data operations.
type {Entity}Repository interface {
    Create(ctx context.Context, entity *models.{Entity}) error
    GetByID(ctx context.Context, gid string) (*models.{Entity}, error)
    List(ctx context.Context, cursor string, limit int) ([]*models.{Entity}, string, error)
    Update(ctx context.Context, entity *models.{Entity}) error
    Delete(ctx context.Context, gid string) error
    // Add relationship methods as needed...
}
```

### Step 4: Implement Repository (`internal/repository/{entity}_postgres.go`)

```go
package repository

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
    "asana-api/internal/models"
)

type {Entity}PostgresRepository struct {
    db *sql.DB
}

func New{Entity}PostgresRepository(db *sql.DB) {Entity}Repository {
    return &{Entity}PostgresRepository{db: db}
}

func (r *{Entity}PostgresRepository) Create(ctx context.Context, entity *models.{Entity}) error {
    query := `
        INSERT INTO {entities} (gid, resource_type, name, created_at, modified_at)
        VALUES ($1, $2, $3, $4, $5)`
    
    _, err := r.db.ExecContext(ctx, query,
        entity.GID, entity.ResourceType, entity.Name,
        entity.CreatedAt, entity.ModifiedAt,
    )
    if err != nil {
        return fmt.Errorf("failed to create {entity}: %w", err)
    }
    return nil
}

func (r *{Entity}PostgresRepository) GetByID(ctx context.Context, gid string) (*models.{Entity}, error) {
    query := `SELECT gid, resource_type, name, created_at, modified_at FROM {entities} WHERE gid = $1`
    
    entity := &models.{Entity}{}
    err := r.db.QueryRowContext(ctx, query, gid).Scan(
        &entity.GID, &entity.ResourceType, &entity.Name,
        &entity.CreatedAt, &entity.ModifiedAt,
    )
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, fmt.Errorf("{entity} with gid %s not found: %w", gid, err)
        }
        return nil, fmt.Errorf("failed to get {entity}: %w", err)
    }
    return entity, nil
}

func (r *{Entity}PostgresRepository) List(ctx context.Context, cursor string, limit int) ([]*models.{Entity}, string, error) {
    query := `
        SELECT gid, resource_type, name, created_at, modified_at
        FROM {entities}
        WHERE gid > $1
        ORDER BY gid
        LIMIT $2`
    
    rows, err := r.db.QueryContext(ctx, query, cursor, limit)
    if err != nil {
        return nil, "", fmt.Errorf("failed to list {entities}: %w", err)
    }
    defer rows.Close()
    
    var entities []*models.{Entity}
    var lastGID string
    
    for rows.Next() {
        entity := &models.{Entity}{}
        if err := rows.Scan(&entity.GID, &entity.ResourceType, &entity.Name,
            &entity.CreatedAt, &entity.ModifiedAt); err != nil {
            return nil, "", fmt.Errorf("failed to scan {entity}: %w", err)
        }
        entities = append(entities, entity)
        lastGID = entity.GID
    }
    
    nextCursor := ""
    if len(entities) == limit {
        nextCursor = lastGID
    }
    
    return entities, nextCursor, nil
}

func (r *{Entity}PostgresRepository) Update(ctx context.Context, entity *models.{Entity}) error {
    query := `
        UPDATE {entities} SET
            name = $2, modified_at = NOW()
        WHERE gid = $1`
    
    result, err := r.db.ExecContext(ctx, query, entity.GID, entity.Name)
    if err != nil {
        return fmt.Errorf("failed to update {entity}: %w", err)
    }
    
    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return fmt.Errorf("{entity} with gid %s not found", entity.GID)
    }
    return nil
}

func (r *{Entity}PostgresRepository) Delete(ctx context.Context, gid string) error {
    query := `DELETE FROM {entities} WHERE gid = $1`
    result, err := r.db.ExecContext(ctx, query, gid)
    if err != nil {
        return fmt.Errorf("failed to delete {entity}: %w", err)
    }
    
    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return fmt.Errorf("{entity} with gid %s not found", gid)
    }
    return nil
}
```

### Step 5: Create Service (`internal/service/{entity}_service.go`)

```go
package service

import (
    "context"
    "errors"
    "fmt"
    "strings"
    "time"
    "asana-api/internal/models"
    "asana-api/internal/repository"
)

type {Entity}Service struct {
    repo repository.{Entity}Repository
}

func New{Entity}Service(repo repository.{Entity}Repository) *{Entity}Service {
    return &{Entity}Service{repo: repo}
}

func (s *{Entity}Service) Create{Entity}(ctx context.Context, entity *models.{Entity}) error {
    if err := s.validateForCreation(entity); err != nil {
        return fmt.Errorf("{entity} validation failed: %w", err)
    }
    
    // Set defaults
    if entity.ResourceType == "" {
        entity.ResourceType = "{entity}"
    }
    now := time.Now().UTC()
    if entity.CreatedAt.IsZero() {
        entity.CreatedAt = now
    }
    if entity.ModifiedAt.IsZero() {
        entity.ModifiedAt = now
    }
    
    return s.repo.Create(ctx, entity)
}

func (s *{Entity}Service) Get{Entity}ByID(ctx context.Context, gid string) (*models.{Entity}, error) {
    if err := s.validateGID(gid); err != nil {
        return nil, fmt.Errorf("invalid {entity} GID: %w", err)
    }
    return s.repo.GetByID(ctx, gid)
}

func (s *{Entity}Service) List{Entity}s(ctx context.Context, cursor string, limit int) ([]*models.{Entity}, string, error) {
    if limit <= 0 {
        limit = 50
    }
    if limit > 100 {
        limit = 100
    }
    return s.repo.List(ctx, cursor, limit)
}

func (s *{Entity}Service) Update{Entity}(ctx context.Context, entity *models.{Entity}) error {
    if err := s.validateForUpdate(entity); err != nil {
        return fmt.Errorf("{entity} validation failed: %w", err)
    }
    return s.repo.Update(ctx, entity)
}

func (s *{Entity}Service) Delete{Entity}(ctx context.Context, gid string) error {
    if err := s.validateGID(gid); err != nil {
        return fmt.Errorf("invalid {entity} GID: %w", err)
    }
    return s.repo.Delete(ctx, gid)
}

func (s *{Entity}Service) validateForCreation(entity *models.{Entity}) error {
    if entity == nil {
        return errors.New("{entity} cannot be nil")
    }
    if err := s.validateGID(entity.GID); err != nil {
        return err
    }
    if strings.TrimSpace(entity.Name) == "" {
        return errors.New("{entity} name is required")
    }
    return nil
}

func (s *{Entity}Service) validateForUpdate(entity *models.{Entity}) error {
    if entity == nil {
        return errors.New("{entity} cannot be nil")
    }
    return s.validateGID(entity.GID)
}

func (s *{Entity}Service) validateGID(gid string) error {
    if strings.TrimSpace(gid) == "" {
        return errors.New("GID cannot be empty")
    }
    if len(gid) > 255 {
        return errors.New("GID is too long")
    }
    if strings.Contains(gid, " ") {
        return errors.New("GID cannot contain spaces")
    }
    return nil
}
```

### Step 6: Create Handler (`internal/handler/{entity}_handler.go`)

```go
package handler

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
    "strings"
    "asana-api/internal/models"
    "asana-api/internal/service"
    "github.com/gorilla/mux"
)

type {Entity}Handler struct {
    service *service.{Entity}Service
}

func New{Entity}Handler(service *service.{Entity}Service) *{Entity}Handler {
    return &{Entity}Handler{service: service}
}

// Create{Entity} handles POST /{entities}
func (h *{Entity}Handler) Create{Entity}(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    // Parse wrapped request {"data": {...}}
    var wrapper struct {
        Data models.{Entity}Request `json:"data"`
    }
    if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
        h.writeError(w, http.StatusBadRequest, "Invalid JSON in request body", 
            "Ensure the request body contains valid JSON", "invalid_request_body")
        return
    }
    req := wrapper.Data
    
    // Generate GID
    gid := strings.ReplaceAll(req.Name, " ", "_") + "_{entity}"
    
    entity := &models.{Entity}{
        GID:          gid,
        ResourceType: "{entity}",
        Name:         req.Name,
    }
    
    if err := h.service.Create{Entity}(ctx, entity); err != nil {
        h.handleServiceError(w, err)
        return
    }
    
    h.writeSuccess(w, http.StatusCreated, entity)
}

// Get{Entity} handles GET /{entities}/{{entity}_gid}
func (h *{Entity}Handler) Get{Entity}(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    vars := mux.Vars(r)
    gid := vars["{entity}_gid"]
    if gid == "" {
        h.writeError(w, http.StatusBadRequest, "Invalid {entity} GID", 
            "{Entity} GID is required in the URL path", "invalid_gid")
        return
    }
    
    entity, err := h.service.Get{Entity}ByID(ctx, gid)
    if err != nil {
        h.handleServiceError(w, err)
        return
    }
    
    h.writeSuccess(w, http.StatusOK, entity)
}

// List{Entity}s handles GET /{entities}
func (h *{Entity}Handler) List{Entity}s(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    cursor := r.URL.Query().Get("offset")
    limit := h.parseLimit(r)
    
    entities, nextCursor, err := h.service.List{Entity}s(ctx, cursor, limit)
    if err != nil {
        h.handleServiceError(w, err)
        return
    }
    
    response := map[string]interface{}{
        "data": entities,
    }
    if nextCursor != "" {
        response["next_page"] = map[string]interface{}{
            "offset": nextCursor,
            "path":   r.URL.Path,
            "uri":    r.URL.Path + "?offset=" + nextCursor + "&limit=" + strconv.Itoa(limit),
        }
    } else {
        response["next_page"] = nil
    }
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
}

// Update{Entity} handles PUT /{entities}/{{entity}_gid}
func (h *{Entity}Handler) Update{Entity}(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    vars := mux.Vars(r)
    gid := vars["{entity}_gid"]
    if gid == "" {
        h.writeError(w, http.StatusBadRequest, "Invalid {entity} GID", 
            "{Entity} GID is required in the URL path", "invalid_gid")
        return
    }
    
    var wrapper struct {
        Data models.{Entity}Request `json:"data"`
    }
    if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
        h.writeError(w, http.StatusBadRequest, "Invalid JSON", 
            "Ensure the request body contains valid JSON", "invalid_request_body")
        return
    }
    req := wrapper.Data
    
    // Get existing
    existing, err := h.service.Get{Entity}ByID(ctx, gid)
    if err != nil {
        h.handleServiceError(w, err)
        return
    }
    
    // Merge fields (only update non-empty)
    if req.Name != "" {
        existing.Name = req.Name
    }
    
    if err := h.service.Update{Entity}(ctx, existing); err != nil {
        h.handleServiceError(w, err)
        return
    }
    
    updated, _ := h.service.Get{Entity}ByID(ctx, gid)
    h.writeSuccess(w, http.StatusOK, updated)
}

// Delete{Entity} handles DELETE /{entities}/{{entity}_gid}
func (h *{Entity}Handler) Delete{Entity}(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    vars := mux.Vars(r)
    gid := vars["{entity}_gid"]
    
    if err := h.service.Delete{Entity}(ctx, gid); err != nil {
        h.handleServiceError(w, err)
        return
    }
    
    h.writeSuccess(w, http.StatusOK, map[string]interface{}{})
}

func (h *{Entity}Handler) parseLimit(r *http.Request) int {
    limitStr := r.URL.Query().Get("limit")
    limit := 50
    if limitStr != "" {
        if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 {
            limit = parsed
            if limit > 100 {
                limit = 100
            }
        }
    }
    return limit
}

func (h *{Entity}Handler) writeSuccess(w http.ResponseWriter, status int, data interface{}) {
    WriteSuccess(w, status, data)
}

func (h *{Entity}Handler) writeError(w http.ResponseWriter, status int, message, help, phrase string) {
    WriteError(w, status, message, help, phrase)
}

func (h *{Entity}Handler) handleServiceError(w http.ResponseWriter, err error) {
    errMsg := err.Error()
    if strings.Contains(errMsg, "not found") {
        h.writeError(w, http.StatusNotFound, "{Entity} not found", 
            "The requested {entity} does not exist", "{entity}_not_found")
        return
    }
    if strings.Contains(errMsg, "validation failed") || strings.Contains(errMsg, "required") {
        h.writeError(w, http.StatusBadRequest, errMsg, "Please check your input data", "validation_error")
        return
    }
    h.writeError(w, http.StatusInternalServerError, "Internal server error", 
        "An unexpected error occurred", "internal_error")
}
```

### Step 7: Create Routes (`internal/handler/{entity}_routes.go`)

```go
package handler

import (
    "asana-api/internal/service"
    "github.com/gorilla/mux"
)

func Register{Entity}Routes(router *mux.Router, service *service.{Entity}Service) {
    handler := New{Entity}Handler(service)
    
    api := router.PathPrefix("").Subrouter()
    
    // CRUD endpoints
    api.HandleFunc("/{entities}", handler.Create{Entity}).Methods("POST")
    api.HandleFunc("/{entities}", handler.List{Entity}s).Methods("GET")
    api.HandleFunc("/{entities}/{{entity}_gid}", handler.Get{Entity}).Methods("GET")
    api.HandleFunc("/{entities}/{{entity}_gid}", handler.Update{Entity}).Methods("PUT")
    api.HandleFunc("/{entities}/{{entity}_gid}", handler.Delete{Entity}).Methods("DELETE")
}
```

### Step 8: Add Database Schema (`migrations/000001_initial_schema.up.sql`)

```sql
-- {Entity}s table
CREATE TABLE IF NOT EXISTS {entities} (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT '{entity}' CHECK (resource_type = '{entity}'),
    name VARCHAR(255) NOT NULL,
    -- Add other fields...
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_{entities}_name ON {entities}(name);

-- Trigger for auto-update modified_at
DROP TRIGGER IF EXISTS update_{entities}_modified_at ON {entities};
CREATE TRIGGER update_{entities}_modified_at 
    BEFORE UPDATE ON {entities} 
    FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();

-- Seed data for testing
INSERT INTO {entities} (gid, resource_type, name)
VALUES ('{entity}_1', '{entity}', 'Default {Entity}')
ON CONFLICT (gid) DO NOTHING;
```

### Step 9: Wire Up in Server (`internal/server/server.go`)

Add to `NewServer()`:
```go
// Initialize {entity} layer
{entity}Repo := repository.New{Entity}PostgresRepository(db)
{entity}Service := service.New{Entity}Service({entity}Repo)
handler.Register{Entity}Routes(router, {entity}Service)
```

### Step 10: Create Comparison Script

Create `compare_{entities}_apis.sh`:
```bash
#!/bin/bash

ASANA_TOKEN="YOUR_TOKEN"
LOCAL_URL="http://localhost:8080"
ASANA_URL="https://app.asana.com/api/1.0"
LOCAL_{ENTITY}="{entity}_1"
ASANA_{ENTITY}="ASANA_GID"  # Get from Asana API

# Test POST /{entities}
echo "Testing POST /{entities}..."
LOCAL_RESP=$(curl -s -X POST "$LOCAL_URL/{entities}" \
  -H "Content-Type: application/json" \
  -d '{"data":{"name":"Test {Entity}"}}')
ASANA_RESP=$(curl -s -X POST "$ASANA_URL/{entities}" \
  -H "Authorization: Bearer $ASANA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"data":{"name":"Test {Entity}"}}')

echo "Local: $LOCAL_RESP"
echo "Asana: $ASANA_RESP"

# Test GET /{entities}
# ... add more tests
```

---

## 5. Request/Response Format

### Success Response
```json
{
    "data": {
        "gid": "12345",
        "resource_type": "task",
        "name": "My Task"
    }
}
```

### List Response
```json
{
    "data": [
        {"gid": "1", "resource_type": "task", "name": "Task 1"},
        {"gid": "2", "resource_type": "task", "name": "Task 2"}
    ],
    "next_page": {
        "offset": "2",
        "path": "/tasks",
        "uri": "/tasks?offset=2&limit=50"
    }
}
```

### Error Response
```json
{
    "errors": [
        {
            "message": "Task not found",
            "help": "The requested task does not exist",
            "phrase": "task_not_found"
        }
    ]
}
```

### Request Body (Create/Update)
```json
{
    "data": {
        "name": "My Task",
        "workspace": "workspace_gid",
        "notes": "Optional notes"
    }
}
```

---

## 6. Database Schema Conventions

### Table Naming
- Use **plural lowercase**: `tasks`, `projects`, `workspaces`
- Junction tables: `task_projects`, `project_followers`

### Column Naming
- Use **snake_case**: `created_at`, `resource_type`, `workspace_gid`
- Foreign keys: `{entity}_gid` (e.g., `workspace_gid`, `project_gid`)

### Standard Columns
Every entity table should have:
```sql
gid VARCHAR(255) PRIMARY KEY,
resource_type VARCHAR(50) NOT NULL DEFAULT '{entity}',
name VARCHAR(255) NOT NULL,
created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
```

### Handling NULLs in Go
```go
var nullableField sql.NullString
// In Scan:
err := rows.Scan(&nullableField)
// After Scan:
if nullableField.Valid {
    entity.Field = nullableField.String
}
```

---

## 7. Testing & Comparison

### Run Local Tests
```bash
cd /Users/basavaprasadnagur/Desktop/asana
docker-compose up -d
bash compare_apis.sh
```

### Get Your Asana Token
1. Go to https://app.asana.com/0/developer-console
2. Create a Personal Access Token
3. Update `ASANA_TOKEN` in comparison scripts

### Get Your Workspace GID
```bash
curl "https://app.asana.com/api/1.0/workspaces" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### Comparison Checklist
- [ ] Same HTTP status codes
- [ ] Same response envelope (`{"data": ...}` or `{"errors": [...]}`)
- [ ] Same field names (check JSON tags)
- [ ] Same pagination format (`next_page`)
- [ ] Same error structure

---

## 8. Common Patterns

### Many-to-Many Relationships

**Junction Table:**
```sql
CREATE TABLE IF NOT EXISTS task_projects (
    task_gid VARCHAR(255) NOT NULL REFERENCES tasks(gid) ON DELETE CASCADE,
    project_gid VARCHAR(255) NOT NULL REFERENCES projects(gid) ON DELETE CASCADE,
    PRIMARY KEY (task_gid, project_gid)
);
```

**Repository Methods:**
```go
func (r *Repo) AddTaskToProject(ctx context.Context, taskGID, projectGID string) error {
    query := `INSERT INTO task_projects (task_gid, project_gid) VALUES ($1, $2) ON CONFLICT DO NOTHING`
    _, err := r.db.ExecContext(ctx, query, taskGID, projectGID)
    return err
}

func (r *Repo) GetTaskProjects(ctx context.Context, taskGID string) ([]*models.ProjectCompact, error) {
    query := `
        SELECT p.gid, p.resource_type, p.name
        FROM projects p
        INNER JOIN task_projects tp ON p.gid = tp.project_gid
        WHERE tp.task_gid = $1`
    // ... scan rows
}
```

### Nested Endpoint Pattern
For endpoints like `GET /projects/{project_gid}/tasks`:

```go
// In project_handler.go
func (h *ProjectHandler) GetProjectTasks(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    projectGID := vars["project_gid"]
    
    tasks, _, err := h.taskService.ListTasksByProject(ctx, projectGID, cursor, limit)
    // ...
}

// In project_routes.go
api.HandleFunc("/projects/{project_gid}/tasks", handler.GetProjectTasks).Methods("GET")
```

### Partial Updates (PATCH/PUT)
```go
// Only update fields that are provided (non-empty)
if req.Name != "" {
    existing.Name = req.Name
}
if req.Notes != "" {
    existing.Notes = req.Notes
}
// Pointers for optional fields
if req.Completed != nil {
    existing.Completed = *req.Completed
}
```

---

## 9. Checklist

### Before Starting
- [ ] Research Asana API endpoints in `asana_oas.yaml`
- [ ] List all fields from Asana spec
- [ ] Identify relationships to other entities
- [ ] Note required vs optional fields

### Implementation
- [ ] Create model in `internal/models/{entity}.go`
- [ ] Create repository interface in `internal/repository/{entity}_repository.go`
- [ ] Implement PostgreSQL repository in `internal/repository/{entity}_postgres.go`
- [ ] Create service in `internal/service/{entity}_service.go`
- [ ] Create handler in `internal/handler/{entity}_handler.go`
- [ ] Create routes in `internal/handler/{entity}_routes.go`
- [ ] Add database schema in `migrations/000001_initial_schema.up.sql`
- [ ] Wire up in `internal/server/server.go`

### Testing
- [ ] Rebuild Docker: `docker-compose down -v && docker-compose up -d`
- [ ] Test with curl manually
- [ ] Create comparison script
- [ ] Run comparison against Asana API
- [ ] Verify all tests pass

### Response Format Verification
- [ ] Success: `{"data": {...}}`
- [ ] List: `{"data": [...], "next_page": ...}`
- [ ] Error: `{"errors": [...]}`
- [ ] Status codes match Asana

---

## Quick Reference

### Rebuild & Test
```bash
cd /Users/basavaprasadnagur/Desktop/asana
docker-compose down -v && docker-compose up -d
sleep 5
bash compare_apis.sh
bash compare_workspace_project_apis.sh
```

### View Logs
```bash
docker logs asana_api -f
```

### Query Database
```bash
docker exec asana_postgres psql -U postgres -d asana_api -c "SELECT * FROM {entities};"
```

### Curl Test Template
```bash
# Create
curl -X POST "http://localhost:8080/{entities}" \
  -H "Content-Type: application/json" \
  -d '{"data":{"name":"Test"}}'

# Get
curl "http://localhost:8080/{entities}/{gid}"

# List
curl "http://localhost:8080/{entities}?limit=10"

# Update
curl -X PUT "http://localhost:8080/{entities}/{gid}" \
  -H "Content-Type: application/json" \
  -d '{"data":{"name":"Updated"}}'

# Delete
curl -X DELETE "http://localhost:8080/{entities}/{gid}"
```

---

## Asana API Reference Links

- **OpenAPI Spec**: `asana_oas.yaml` (in project root)
- **REST API Docs**: https://developers.asana.com/reference/rest-api-reference
- **Error Handling**: https://developers.asana.com/docs/errors
- **Pagination**: https://developers.asana.com/docs/pagination

---

*Last Updated: January 21, 2026*
