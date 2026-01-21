# Asana Backend Replica – Source of Truth

## 1. Purpose of This Document

This document is the **single source of truth** for the Asana Backend Replica assignment.

All implementation decisions (architecture, entities, APIs, database design, validations, and coding practices) **must strictly adhere to**:
- The assignment document
- The official Asana REST API reference
- The Asana OpenAPI specification (`asana_oas.yaml`)

This document **will not be modified** after creation.

---

## 2. Problem Statement (As per Assignment)

Build a backend service that **replicates the core functionality of the Asana product** by implementing APIs that are **functionally equivalent** to the official Asana REST API.

The system must:
- Match API behavior exactly
- Handle edge cases consistently
- Use proper domain modeling
- Be production-ready and containerized

---

## 3. Authoritative References

The following references are treated as **absolute sources of truth**:

1. Assignment Document  
   *Scaler | Backend Onsite Assignment*

2. Asana REST API Reference  
   https://developers.asana.com/reference/rest-api-reference

3. Asana OpenAPI Specification  
   https://raw.githubusercontent.com/Asana/openapi/master/defs/asana_oas.yaml

If there is any ambiguity:
1. OpenAPI spec takes precedence
2. REST API reference next
3. Assignment document last

---

## 4. Functional Requirements

1. Implement APIs exactly as defined in the Asana REST API.
2. Ensure parity in:
   - Endpoints
   - HTTP methods
   - Request/response formats
   - Status codes
3. Handle edge cases and invalid inputs consistent with Asana behavior.
4. Design and use a proper database schema representing Asana entities and relationships.
5. Enforce schema-level and API-level validations.
6. Ideally provide a way to validate responses against the official Asana API.
7. Dockerize the entire backend service.

---

## 5. Non-Functional Requirements

1. Production-ready code with stability and reliability.
2. Clean, maintainable, and readable code.
3. Reusable and scalable implementation approach.
4. Use only open-source libraries with commercial-friendly licenses.
5. Follow Go best practices and Uber Go Style Guide.
6. Complete within strict time constraints (4–7 hours).
7. Provide a clear code walkthrough and demo readiness.

---

## 6. Architectural Principles

- **Single backend service (monolith)**
- **REST API only**
- **Synchronous request/response**
- **No distributed systems or async pipelines**
- **Minimal HLD, LLD-heavy**

### Layered Architecture
HTTP Handler → Service → Repository → Database

Responsibilities:
- Handler: HTTP concerns only
- Service: Business logic and validation
- Repository: Data persistence
- Models: Domain representation

---

## 7. Coding Standards

- Language: **Go**
- Follow **Uber Go Style Guide**
- Explicit error handling
- Context propagation (`context.Context`)
- Constructor-based dependency injection
- No global mutable state
- Minimal abstractions
- No speculative features

---

## 8. Canonical Asana API Resource Entities

The following entities are defined **exactly as per Asana APIs**.

### Identity & Access
- User
- Workspace
- Organization (Workspace variant)

### Teams & Memberships
- Team
- Membership
- TeamMembership
- ProjectMembership

### Work Management
- Project
- Section
- Task
- Subtask (Task with parent)

### Collaboration
- Story

### Attachments
- Attachment

### Customization
- CustomField
- CustomFieldSetting
- EnumOption

### Organization & Grouping
- Tag
- Portfolio
- PortfolioItem

### Goals & Planning
- Goal
- GoalRelationship
- TimePeriod

### Events & Integrations
- Event
- Webhook

### API Usage
- AccessToken

No internal-only or inferred entities are allowed.

---

## 9. Data Modeling Rules

- Use Asana `gid` as the primary identifier (string).
- Maintain referential integrity between entities.
- Model relationships exactly as per API behavior.
- Subtasks are tasks with a parent reference.
- Avoid storing redundant or speculative fields.

---

## 10. API Design Rules

- Response envelope must always be:
  ```json
  { "data": ... }
  	•	Error responses must follow Asana format:
{
  "errors": [
    {
      "message": "...",
      "help": "...",
      "phrase": "..."
    }
  ]
}
	•	Pagination must support limit and offset.
	•	Field naming and casing must match Asana APIs.
	•	IDs are immutable.

## 11. Validation & Edge Case Handling
	- Missing required fields → 400
	•	Invalid GID → 404
	•	Invalid enum values → 400
	•	Empty collections → data: []
	•	Unauthorized access → 401 / 403
	•	Validation behavior must mirror Asana API.

12. Implementation Scope Strategy

Due to time constraints:
	•	A representative subset of APIs will be implemented fully.
	•	Remaining APIs follow the same reusable patterns and are intentionally omitted.

This demonstrates:
	•	API parity
	•	Reusability
	•	Scalability of approach

⸻

13. Containerization
	•	Dockerfile for the API service
	•	docker-compose for API + DB
	•	Single command startup:
        docker-compose up

14. Explicit Non-Goals
	•	No UI
	•	No advanced infra (queues, caching, sharding)
	•	No speculative features
	•	No partial deviations from Asana API behavior

⸻

15. Success Criteria

This project is considered successful if:
	•	API behavior matches Asana for implemented endpoints
	•	Code is clean, minimal, and maintainable
	•	Design is reusable for other platforms (e.g., Jira)
	•	Decisions are clearly explained and defensible

⸻

16. Final Note

This project prioritizes:
	•	Correctness over completeness
	•	Discipline over volume
	•	LLD clarity over HLD complexity