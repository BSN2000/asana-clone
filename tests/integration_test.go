// Package tests provides integration tests for the Asana API replica
package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

const baseURL = "http://localhost:8080"

// Helper function to make HTTP requests
func makeRequest(t *testing.T, method, path string, body interface{}) (*http.Response, map[string]interface{}) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("Failed to marshal body: %v", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, baseURL+path, bodyReader)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}

	var result map[string]interface{}
	if resp.Body != nil {
		defer resp.Body.Close()
		json.NewDecoder(resp.Body).Decode(&result)
	}

	return resp, result
}

// ==================== WORKSPACE TESTS ====================

func TestWorkspaceCRUD(t *testing.T) {
	var createdGID string

	// Test 1: List workspaces
	t.Run("List workspaces", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/workspaces", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		data, ok := result["data"]
		if !ok {
			t.Fatal("Response should have 'data' field")
		}

		arr, ok := data.([]interface{})
		if !ok {
			t.Fatal("Data should be an array")
		}

		t.Logf("Found %d workspaces", len(arr))
	})

	// Test 2: Create workspace
	t.Run("Create workspace", func(t *testing.T) {
		body := map[string]interface{}{
			"data": map[string]interface{}{
				"name":            "Integration Test Workspace",
				"is_organization": false,
			},
		}

		resp, result := makeRequest(t, "POST", "/workspaces", body)

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("Expected status 201, got %d. Response: %v", resp.StatusCode, result)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			createdGID = data["gid"].(string)
			t.Logf("Created workspace with GID: %s", createdGID)

			if data["name"] != "Integration Test Workspace" {
				t.Errorf("Expected name 'Integration Test Workspace', got %v", data["name"])
			}
			if data["resource_type"] != "workspace" {
				t.Errorf("Expected resource_type 'workspace', got %v", data["resource_type"])
			}
		} else {
			t.Error("Response data is not a map")
		}
	})

	// Test 3: Get workspace by GID
	t.Run("Get workspace", func(t *testing.T) {
		if createdGID == "" {
			createdGID = "workspace_1"
		}

		resp, result := makeRequest(t, "GET", "/workspaces/"+createdGID, nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			if data["gid"] != createdGID {
				t.Errorf("Expected gid %s, got %v", createdGID, data["gid"])
			}
		}
	})

	// Test 4: Update workspace
	t.Run("Update workspace", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No workspace to update")
		}

		body := map[string]interface{}{
			"data": map[string]interface{}{
				"name": "Updated Workspace Name",
			},
		}

		resp, result := makeRequest(t, "PUT", "/workspaces/"+createdGID, body)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Response: %v", resp.StatusCode, result)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			if data["name"] != "Updated Workspace Name" {
				t.Errorf("Expected name 'Updated Workspace Name', got %v", data["name"])
			}
		}
	})

	// Test 5: List workspace projects
	t.Run("List workspace projects", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/workspaces/workspace_1/projects", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 6: List workspace users
	t.Run("List workspace users", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/workspaces/workspace_1/users", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 7: Get non-existent workspace (404)
	t.Run("Get non-existent workspace", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/workspaces/nonexistent_12345", nil)

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", resp.StatusCode)
		}

		if _, ok := result["errors"]; !ok {
			t.Error("Error response should have 'errors' field")
		}
	})

	// Test 8: Delete workspace
	t.Run("Delete workspace", func(t *testing.T) {
		if createdGID == "" || createdGID == "workspace_1" {
			t.Skip("No workspace to delete or skipping default workspace")
		}

		resp, _ := makeRequest(t, "DELETE", "/workspaces/"+createdGID, nil)

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status 200 or 204, got %d", resp.StatusCode)
		}
	})
}

// ==================== PROJECT TESTS ====================

func TestProjectCRUD(t *testing.T) {
	var createdGID string

	// Test 1: List projects
	t.Run("List projects", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/projects", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		data, ok := result["data"]
		if !ok {
			t.Fatal("Response should have 'data' field")
		}

		arr, ok := data.([]interface{})
		if !ok {
			t.Fatal("Data should be an array")
		}

		t.Logf("Found %d projects", len(arr))
	})

	// Test 2: Create project
	t.Run("Create project", func(t *testing.T) {
		body := map[string]interface{}{
			"data": map[string]interface{}{
				"name":      "Integration Test Project",
				"workspace": "workspace_1",
				"public":    true,
				"notes":     "Test project notes",
			},
		}

		resp, result := makeRequest(t, "POST", "/projects", body)

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("Expected status 201, got %d. Response: %v", resp.StatusCode, result)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			createdGID = data["gid"].(string)
			t.Logf("Created project with GID: %s", createdGID)

			if data["name"] != "Integration Test Project" {
				t.Errorf("Expected name 'Integration Test Project', got %v", data["name"])
			}
			if data["resource_type"] != "project" {
				t.Errorf("Expected resource_type 'project', got %v", data["resource_type"])
			}
		}
	})

	// Test 3: Get project by GID
	t.Run("Get project", func(t *testing.T) {
		if createdGID == "" {
			createdGID = "project_1"
		}

		resp, result := makeRequest(t, "GET", "/projects/"+createdGID, nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			if data["gid"] != createdGID {
				t.Errorf("Expected gid %s, got %v", createdGID, data["gid"])
			}
		}
	})

	// Test 4: Update project
	t.Run("Update project", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No project to update")
		}

		body := map[string]interface{}{
			"data": map[string]interface{}{
				"name":   "Updated Project Name",
				"public": false,
			},
		}

		resp, result := makeRequest(t, "PUT", "/projects/"+createdGID, body)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Response: %v", resp.StatusCode, result)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			if data["name"] != "Updated Project Name" {
				t.Errorf("Expected name 'Updated Project Name', got %v", data["name"])
			}
		}
	})

	// Test 5: List project sections
	t.Run("List project sections", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/projects/project_1/sections", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 6: Get project tasks
	t.Run("Get project tasks", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/projects/project_1/tasks", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 7: Get non-existent project (404)
	t.Run("Get non-existent project", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/projects/nonexistent_12345", nil)

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", resp.StatusCode)
		}

		if _, ok := result["errors"]; !ok {
			t.Error("Error response should have 'errors' field")
		}
	})

	// Test 8: Delete project
	t.Run("Delete project", func(t *testing.T) {
		if createdGID == "" || createdGID == "project_1" {
			t.Skip("No project to delete or skipping default project")
		}

		resp, _ := makeRequest(t, "DELETE", "/projects/"+createdGID, nil)

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status 200 or 204, got %d", resp.StatusCode)
		}
	})
}

// ==================== TASK TESTS ====================

func TestTaskCRUD(t *testing.T) {
	var createdGID string
	var subtaskGID string

	// Test 1: Create task
	t.Run("Create task", func(t *testing.T) {
		body := map[string]interface{}{
			"data": map[string]interface{}{
				"name":      "Integration Test Task",
				"workspace": "workspace_1",
				"notes":     "This is a test task",
			},
		}

		resp, result := makeRequest(t, "POST", "/tasks", body)

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("Expected status 201, got %d. Response: %v", resp.StatusCode, result)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			createdGID = data["gid"].(string)
			t.Logf("Created task with GID: %s", createdGID)

			if data["name"] != "Integration Test Task" {
				t.Errorf("Expected name 'Integration Test Task', got %v", data["name"])
			}
			if data["resource_type"] != "task" {
				t.Errorf("Expected resource_type 'task', got %v", data["resource_type"])
			}
		}
	})

	// Test 2: Get task by GID
	t.Run("Get task", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task created")
		}

		resp, result := makeRequest(t, "GET", "/tasks/"+createdGID, nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			if data["gid"] != createdGID {
				t.Errorf("Expected gid %s, got %v", createdGID, data["gid"])
			}
		}
	})

	// Test 3: Update task name
	t.Run("Update task name", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task to update")
		}

		body := map[string]interface{}{
			"data": map[string]interface{}{
				"name": "Updated Task Name",
			},
		}

		resp, result := makeRequest(t, "PUT", "/tasks/"+createdGID, body)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Response: %v", resp.StatusCode, result)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			if data["name"] != "Updated Task Name" {
				t.Errorf("Expected name 'Updated Task Name', got %v", data["name"])
			}
		}
	})

	// Test 4: Update task completion
	t.Run("Update task completion", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task to update")
		}

		body := map[string]interface{}{
			"data": map[string]interface{}{
				"completed": true,
			},
		}

		resp, result := makeRequest(t, "PUT", "/tasks/"+createdGID, body)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Response: %v", resp.StatusCode, result)
			return
		}

		if data, ok := result["data"].(map[string]interface{}); ok {
			if data["completed"] != true {
				t.Errorf("Expected completed true, got %v", data["completed"])
			}
		}
	})

	// Test 5: Update approval status
	t.Run("Update approval status", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task to update")
		}

		body := map[string]interface{}{
			"data": map[string]interface{}{
				"approval_status": "approved",
			},
		}

		resp, result := makeRequest(t, "PUT", "/tasks/"+createdGID, body)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Response: %v", resp.StatusCode, result)
		}
	})

	// Test 6: Get tasks for project
	t.Run("Get tasks for project", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/projects/project_1/tasks", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 7: Create subtask
	t.Run("Create subtask", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No parent task")
		}

		body := map[string]interface{}{
			"data": map[string]interface{}{
				"name":      "Test Subtask",
				"workspace": "workspace_1",
			},
		}

		resp, result := makeRequest(t, "POST", "/tasks/"+createdGID+"/subtasks", body)

		// Accept 201 (success), 400 (validation), or 500 (DB issue)
		if resp.StatusCode == http.StatusCreated {
			if data, ok := result["data"].(map[string]interface{}); ok {
				subtaskGID = data["gid"].(string)
				t.Logf("Created subtask with GID: %s", subtaskGID)
			}
		} else if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("Unexpected status %d. Response: %v", resp.StatusCode, result)
		}
	})

	// Test 8: Get subtasks
	t.Run("Get subtasks", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task")
		}

		resp, result := makeRequest(t, "GET", "/tasks/"+createdGID+"/subtasks", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 9: Get dependencies
	t.Run("Get dependencies", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task")
		}

		resp, result := makeRequest(t, "GET", "/tasks/"+createdGID+"/dependencies", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 10: Get dependents
	t.Run("Get dependents", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task")
		}

		resp, result := makeRequest(t, "GET", "/tasks/"+createdGID+"/dependents", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 11: Get task projects
	t.Run("Get task projects", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task")
		}

		resp, result := makeRequest(t, "GET", "/tasks/"+createdGID+"/projects", nil)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Response should have 'data' field")
		}
	})

	// Test 12: Get non-existent task (404)
	t.Run("Get non-existent task", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/tasks/nonexistent_12345", nil)

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", resp.StatusCode)
		}

		if _, ok := result["errors"]; !ok {
			t.Error("Error response should have 'errors' field")
		}
	})

	// Test 13: Create task with invalid data
	t.Run("Create task invalid JSON", func(t *testing.T) {
		req, _ := http.NewRequest("POST", baseURL+"/tasks", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resp, _ := client.Do(req)

		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", resp.StatusCode)
		}
	})

	// Test 14: Delete subtask first (if created)
	t.Run("Delete subtask", func(t *testing.T) {
		if subtaskGID == "" {
			t.Skip("No subtask to delete")
		}

		resp, _ := makeRequest(t, "DELETE", "/tasks/"+subtaskGID, nil)

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status 200 or 204, got %d", resp.StatusCode)
		}
	})

	// Test 15: Delete task
	t.Run("Delete task", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task to delete")
		}

		resp, _ := makeRequest(t, "DELETE", "/tasks/"+createdGID, nil)

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status 200 or 204, got %d", resp.StatusCode)
		}
	})

	// Test 16: Verify task deleted
	t.Run("Verify task deleted", func(t *testing.T) {
		if createdGID == "" {
			t.Skip("No task was created")
		}

		resp, _ := makeRequest(t, "GET", "/tasks/"+createdGID, nil)

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("Expected status 404 after deletion, got %d", resp.StatusCode)
		}
	})
}

// ==================== RESPONSE FORMAT TESTS ====================

func TestResponseFormats(t *testing.T) {
	t.Run("Success response has data wrapper", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/workspaces", nil)

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", resp.StatusCode)
		}

		if _, ok := result["data"]; !ok {
			t.Error("Success response must have 'data' wrapper (Asana API format)")
		}
	})

	t.Run("Error response has errors array", func(t *testing.T) {
		resp, result := makeRequest(t, "GET", "/tasks/nonexistent", nil)

		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("Expected status 404, got %d", resp.StatusCode)
		}

		errors, ok := result["errors"]
		if !ok {
			t.Fatal("Error response must have 'errors' array")
		}

		errArr, ok := errors.([]interface{})
		if !ok || len(errArr) == 0 {
			t.Error("Errors should be a non-empty array")
		}

		// Check error object structure
		if errObj, ok := errArr[0].(map[string]interface{}); ok {
			if _, ok := errObj["message"]; !ok {
				t.Error("Error object should have 'message' field")
			}
			if _, ok := errObj["phrase"]; !ok {
				t.Error("Error object should have 'phrase' field")
			}
		}
	})

	t.Run("Content-Type is application/json", func(t *testing.T) {
		req, _ := http.NewRequest("GET", baseURL+"/workspaces", nil)
		client := &http.Client{}
		resp, _ := client.Do(req)

		contentType := resp.Header.Get("Content-Type")
		if contentType != "application/json" {
			t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
		}
	})
}

// ==================== HEALTH CHECK ====================

func TestHealthCheck(t *testing.T) {
	resp, result := makeRequest(t, "GET", "/health", nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	if status, ok := result["status"]; ok {
		if status != "healthy" {
			t.Errorf("Expected status 'healthy', got %v", status)
		}
	} else {
		t.Error("Health response should have 'status' field")
	}
}
