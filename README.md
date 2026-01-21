# Asana API Replica

A complete Go backend that replicates the Asana REST API. This project implements the exact request/response formats, endpoints, and behaviors as defined in the official Asana OpenAPI specification.

## Features

- **Full REST API Support**: Complete CRUD operations for Tasks, Projects, Workspaces, Users, Sections, and Tags
- **Asana API Compliance**: Request and response formats match the official Asana API exactly
- **PostgreSQL Database**: Persistent storage with proper relationships and constraints
- **Pagination**: Cursor-based pagination with `limit` and `offset` parameters
- **Validation**: Comprehensive input validation matching Asana's requirements
- **Docker Support**: Fully containerized with docker-compose
- **Parity Testing**: Scripts to compare against the real Asana API

---

## Approach & Problem Solving Methodology

The problem was approached with a strong focus on **API contract fidelity**, **correctness**, and **scalability**, rather than attempting brute-force completeness under time constraints.

The steps below describe the exact process followed throughout the project.

### 1. Entity Identification from OpenAPI (First Step)

The first step was to list down all entities directly from the Asana OpenAPI specification provided in the assignment.

- Only entities explicitly defined in the OpenAPI schema were considered
- No inferred or internal-only entities were introduced
- Entity names, fields, and optionality strictly match the API contract

This ensured the system stayed aligned with Asana's domain model from the beginning.

---

### 2. Endpoint Enumeration from OpenAPI

After identifying entities, all endpoints were listed from the OpenAPI paths section.

Each unique combination of:
- HTTP method
- Endpoint path

was treated as a distinct API.

This made the API surface deterministic and measurable, and avoided assumptions about scope.

---

### 3. Domain Design Based on Endpoints and User Flows

Based on the enumerated endpoints and typical Asana user flows (for example: workspace → project → task → subtask), domain boundaries were created.

Domains were designed to:
- Align with real API usage patterns
- Group related behavior together
- Support clean handler → service → repository separation

This ensured the design remained scalable as new entities and APIs were added.

---

### 4. Test Cases Added to Validate User Flows

Test cases were added to ensure that complete user flows worked correctly, not just individual endpoints.

Tests validate:
- Request handling
- Response structure and formatting
- State transitions across entities
- Validation failures and edge cases

This helped ensure correctness at a system level.

---

### 5. Parity Comparison with Real Asana APIs

Implemented APIs were compared directly with the official Asana APIs to ensure eye-to-eye request/response similarity.

The comparison focused on:
- HTTP status codes
- Response payload structure
- Field names and presence
- Error response format and semantics

This ensured behavioral parity, not just schema matching.

---

### 6. Standard Procedure for Adding a New Entity

Every new entity follows the same standardized procedure:

1. Identify the entity in the OpenAPI specification
2. Add the entity to the entity table and domain model
3. List all endpoints associated with the entity
4. Implement handlers, services, and repositories using existing patterns
5. Add test cases for:
   - Happy paths
   - Validation failures
   - Edge cases
6. Compare responses with the real Asana API
7. Do not modify existing code paths unless required
8. Do not commit until all edge cases pass and existing tests remain green

This keeps the system stable and predictable as it grows.

---

### 7. Engineering Principles Followed

- **OpenAPI as the single source of truth**
- **Uber Go coding standards**
- **Minimalistic layered architecture**
- **No speculative abstractions**
- **Correctness and clarity over raw coverage**

---

## Project Structure

```
asana/
├── cmd/api/                    # Application entry point
├── internal/
│   ├── config/                 # Configuration management
│   ├── db/                     # Database connection
│   ├── errors/                 # Custom error types
│   ├── handler/                # HTTP request handlers
│   ├── middleware/             # HTTP middleware (logging, recovery)
│   ├── models/                 # Data models (Asana entities)
│   ├── repository/             # Data access layer (PostgreSQL)
│   ├── server/                 # HTTP server setup
│   ├── service/                # Business logic layer
│   └── validation/             # Input validation
├── migrations/                 # Database migrations
├── pkg/
│   ├── pagination/             # Pagination utilities
│   └── response/               # Response helpers
├── tests/                      # Unit and integration tests
├── tools/parity-harness/       # Parity test harness
├── docker/                     # Docker configuration
├── compare_apis.sh             # Task API comparison script
├── compare_workspace_project_apis.sh  # Workspace/Project comparison
└── test_task_apis.sh           # Local API test script
```

## Documentation

| File | Description |
|------|-------------|
| `SOURCE_OF_TRUTH.md` | Core rules and constraints for the project |
| `IMPLEMENTATION_GUIDE.md` | Step-by-step guide to implement new entities |

---

## Quick Start

### Prerequisites

- Go 1.21+
- Docker and Docker Compose

### Start the Application

```bash
# Start services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f api

# Stop services
docker-compose down

# Reset database (fresh start)
docker-compose down -v && docker-compose up -d
```

### Running Locally (without Docker)

```bash
# Install dependencies
go mod download

# Set environment variables
export PORT=8080
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=asana_api
export DB_SSL_MODE=disable

# Run the application
go run cmd/api/main.go
```

---

## API Endpoints

### Tasks (20 endpoints)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/tasks` | Create a task |
| GET | `/tasks` | List tasks (requires filter) |
| GET | `/tasks/{task_gid}` | Get a task |
| PUT | `/tasks/{task_gid}` | Update a task |
| DELETE | `/tasks/{task_gid}` | Delete a task |
| GET | `/projects/{project_gid}/tasks` | List tasks in project |
| GET | `/sections/{section_gid}/tasks` | List tasks in section |
| GET | `/tags/{tag_gid}/tasks` | List tasks with tag |
| GET | `/user_task_lists/{user_task_list_gid}/tasks` | List tasks in user task list |
| GET | `/workspaces/{workspace_gid}/tasks/custom_id/{custom_id}` | Get task by custom ID |
| GET | `/workspaces/{workspace_gid}/tasks/search` | Search tasks in workspace |
| GET | `/tasks/{task_gid}/subtasks` | List subtasks |
| POST | `/tasks/{task_gid}/subtasks` | Create subtask |
| GET | `/tasks/{task_gid}/dependencies` | Get task dependencies |
| GET | `/tasks/{task_gid}/dependents` | Get task dependents |
| POST | `/tasks/{task_gid}/addDependencies` | Add dependencies |
| POST | `/tasks/{task_gid}/removeDependencies` | Remove dependencies |
| POST | `/tasks/{task_gid}/setParent` | Set parent task |
| POST | `/tasks/{task_gid}/duplicate` | Duplicate task |
| GET | `/tasks/{task_gid}/projects` | Get task's projects |

### Projects (11 endpoints)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/projects` | Create a project |
| GET | `/projects` | List projects |
| GET | `/projects/{project_gid}` | Get a project |
| PUT | `/projects/{project_gid}` | Update a project |
| DELETE | `/projects/{project_gid}` | Delete a project |
| POST | `/projects/{project_gid}/addTask` | Add task to project |
| POST | `/projects/{project_gid}/removeTask` | Remove task from project |
| GET | `/projects/{project_gid}/sections` | List project sections |
| POST | `/projects/{project_gid}/sections` | Create project section |
| GET | `/projects/{project_gid}/project_memberships` | List project memberships |
| GET | `/projects/{project_gid}/status_updates` | List project status updates |

### Workspaces (10 endpoints)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/workspaces` | Create a workspace |
| GET | `/workspaces` | List workspaces |
| GET | `/workspaces/{workspace_gid}` | Get a workspace |
| PUT | `/workspaces/{workspace_gid}` | Update a workspace |
| DELETE | `/workspaces/{workspace_gid}` | Delete a workspace |
| GET | `/workspaces/{workspace_gid}/projects` | List workspace projects |
| GET | `/workspaces/{workspace_gid}/users` | List workspace users |
| POST | `/workspaces/{workspace_gid}/addUser` | Add user to workspace |
| POST | `/workspaces/{workspace_gid}/removeUser` | Remove user from workspace |
| GET | `/workspaces/{workspace_gid}/custom_fields` | List workspace custom fields |

### Users (6 endpoints)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/users` | Create a user |
| GET | `/users` | List users |
| GET | `/users?email={email}` | Get user by email |
| GET | `/users/{user_gid}` | Get a user |
| PUT | `/users/{user_gid}` | Update a user |
| DELETE | `/users/{user_gid}` | Delete a user |

### Sections (5 endpoints)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/sections` | Create a section |
| GET | `/sections` | List sections (requires project filter) |
| GET | `/sections/{section_gid}` | Get a section |
| PUT | `/sections/{section_gid}` | Update a section |
| DELETE | `/sections/{section_gid}` | Delete a section |

### Tags (5 endpoints)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/tags` | Create a tag |
| GET | `/tags?workspace={workspace}` | List tags in workspace |
| GET | `/tags/{tag_gid}` | Get a tag |
| PUT | `/tags/{tag_gid}` | Update a tag |
| DELETE | `/tags/{tag_gid}` | Delete a tag |

**Total: 57 endpoints implemented**

---

## Request/Response Format

### Success Response
```json
{
  "data": {
    "gid": "task_123",
    "resource_type": "task",
    "name": "My Task"
  }
}
```

### List Response
```json
{
  "data": [
    {"gid": "task_1", "name": "Task 1"},
    {"gid": "task_2", "name": "Task 2"}
  ],
  "next_page": {
    "offset": "task_2",
    "path": "/tasks?limit=10&offset=task_2",
    "uri": "http://localhost:8080/tasks?limit=10&offset=task_2"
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

---

## Testing

### Run Unit Tests
```bash
go test ./tests/... -v
```

### Test Local API
```bash
bash test_task_apis.sh
```

### Compare with Real Asana API
```bash
# Set your Asana credentials
export ASANA_TOKEN="your_asana_personal_access_token"
export ASANA_WORKSPACE="your_workspace_gid"

# Compare Task APIs
bash compare_apis.sh

# Compare Workspace/Project APIs
bash compare_workspace_project_apis.sh
```

---

## Example Requests

### Create a Task
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "name": "My First Task",
      "workspace": "workspace_1",
      "notes": "Task description"
    }
  }'
```

### Update Approval Status
```bash
curl -X PUT http://localhost:8080/tasks/{task_gid} \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "approval_status": "approved"
    }
  }'
```

### Create a Project
```bash
curl -X POST http://localhost:8080/projects \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "name": "My Project",
      "workspace": "workspace_1"
    }
  }'
```

---

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8080 | Server port |
| `DB_HOST` | localhost | PostgreSQL host |
| `DB_PORT` | 5432 | PostgreSQL port |
| `DB_USER` | postgres | Database user |
| `DB_PASSWORD` | postgres | Database password |
| `DB_NAME` | asana_api | Database name |
| `DB_SSL_MODE` | disable | SSL mode |

---

## Adding New Entities

See `IMPLEMENTATION_GUIDE.md` for a step-by-step guide on implementing new API entities.

---

## License

MIT License
