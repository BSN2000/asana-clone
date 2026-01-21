#!/bin/bash

# Comprehensive Task API Test Script
# Tests all 19 Task API endpoints with actual data flow

set -e

BASE_URL="${BASE_URL:-http://localhost:8080}"
TIMESTAMP=$(date +%s)

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

PASSED=0
FAILED=0

log_test() {
    echo -e "\n${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${BLUE}Test: $1${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
}

check_status() {
    local expected="$1"
    local actual="$2"
    local name="$3"
    
    if [ "$actual" == "$expected" ]; then
        echo -e "${GREEN}✓ PASS${NC} - $name (status: $actual)"
        PASSED=$((PASSED + 1))
        return 0
    else
        echo -e "${RED}✗ FAIL${NC} - $name (expected: $expected, got: $actual)"
        FAILED=$((FAILED + 1))
        return 1
    fi
}

# Wait for API
echo "Waiting for API..."
for i in {1..10}; do
    curl -s "$BASE_URL/health" > /dev/null && break
    sleep 1
done

echo -e "\n${YELLOW}╔════════════════════════════════════════════════════════════╗${NC}"
echo -e "${YELLOW}║           COMPREHENSIVE TASK API TEST SUITE                 ║${NC}"
echo -e "${YELLOW}╚════════════════════════════════════════════════════════════╝${NC}"
echo "Base URL: $BASE_URL"
echo "Timestamp: $TIMESTAMP"

# ==================== 1. POST /tasks - Create Task ====================
log_test "1. POST /tasks - Create a new task"
TASK_GID="task_test_$TIMESTAMP"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/tasks" \
    -H "Content-Type: application/json" \
    -d "{\"data\":{\"name\":\"Test Task $TIMESTAMP\",\"workspace\":\"workspace_1\",\"notes\":\"This is a test task\"}}")
STATUS=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')
check_status "201" "$STATUS" "Create task"
TASK_GID=$(echo "$BODY" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null || echo "")
echo "Created task GID: $TASK_GID"

# ==================== 2. GET /tasks - List Tasks ====================
log_test "2. GET /tasks - List tasks (assignee + workspace)"
# Asana requires: exactly one of project, tag, section, user task list, or assignee + workspace
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/tasks?assignee=user_test&workspace=workspace_1&limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "List tasks"

# ==================== 3. GET /tasks/{task_gid} - Get Task ====================
log_test "3. GET /tasks/{task_gid} - Get specific task"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/tasks/$TASK_GID")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get task"

# ==================== 4. PUT /tasks/{task_gid} - Update Task ====================
log_test "4. PUT /tasks/{task_gid} - Update task"
RESPONSE=$(curl -s -w "\n%{http_code}" -X PUT "$BASE_URL/tasks/$TASK_GID" \
    -H "Content-Type: application/json" \
    -d "{\"data\":{\"name\":\"Updated Task $TIMESTAMP\",\"notes\":\"Updated notes\"}}")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Update task"

# ==================== 5. GET /projects/{project_gid}/tasks ====================
log_test "5. GET /projects/{project_gid}/tasks - Get tasks for project"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/projects/project_1/tasks?limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get tasks for project"

# ==================== 6. GET /sections/{section_gid}/tasks ====================
log_test "6. GET /sections/{section_gid}/tasks - Get tasks for section"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/sections/section_1/tasks?limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get tasks for section"

# ==================== 7. GET /tags/{tag_gid}/tasks ====================
log_test "7. GET /tags/{tag_gid}/tasks - Get tasks for tag"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/tags/tag_1/tasks?limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get tasks for tag"

# ==================== 8. GET /user_task_lists/{user_task_list_gid}/tasks ====================
log_test "8. GET /user_task_lists/{user_task_list_gid}/tasks - Get tasks for user task list"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/user_task_lists/user_task_list_test/tasks?limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get tasks for user task list"

# ==================== 9. GET /workspaces/{workspace_gid}/tasks/search ====================
log_test "9. GET /workspaces/{workspace_gid}/tasks/search - Search tasks"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/workspaces/workspace_1/tasks/search?text=Test&limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Search tasks"

# ==================== 10. POST /tasks/{task_gid}/subtasks - Create Subtask ====================
log_test "10. POST /tasks/{task_gid}/subtasks - Create subtask"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/tasks/$TASK_GID/subtasks" \
    -H "Content-Type: application/json" \
    -d "{\"data\":{\"name\":\"Subtask of $TASK_GID\",\"workspace\":\"workspace_1\"}}")
STATUS=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')
check_status "201" "$STATUS" "Create subtask"
SUBTASK_GID=$(echo "$BODY" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null || echo "")
echo "Created subtask GID: $SUBTASK_GID"

# ==================== 11. GET /tasks/{task_gid}/subtasks ====================
log_test "11. GET /tasks/{task_gid}/subtasks - Get subtasks"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/tasks/$TASK_GID/subtasks?limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get subtasks"

# ==================== 12. Create second task for dependency tests ====================
log_test "12. Create second task for dependency tests"
TASK2_GID="task_dep_$TIMESTAMP"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/tasks" \
    -H "Content-Type: application/json" \
    -d "{\"data\":{\"name\":\"Dependency Task $TIMESTAMP\",\"workspace\":\"workspace_1\"}}")
STATUS=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')
check_status "201" "$STATUS" "Create dependency task"
TASK2_GID=$(echo "$BODY" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null || echo "")
echo "Created dependency task GID: $TASK2_GID"

# ==================== 13. POST /tasks/{task_gid}/addDependencies ====================
log_test "13. POST /tasks/{task_gid}/addDependencies - Add dependencies"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/tasks/$TASK_GID/addDependencies" \
    -H "Content-Type: application/json" \
    -d "{\"data\":{\"dependencies\":[\"$TASK2_GID\"]}}")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Add dependencies"

# ==================== 14. GET /tasks/{task_gid}/dependencies ====================
log_test "14. GET /tasks/{task_gid}/dependencies - Get dependencies"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/tasks/$TASK_GID/dependencies?limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get dependencies"

# ==================== 15. GET /tasks/{task_gid}/dependents ====================
log_test "15. GET /tasks/{task_gid}/dependents - Get dependents"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/tasks/$TASK2_GID/dependents?limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get dependents"

# ==================== 16. POST /tasks/{task_gid}/removeDependencies ====================
log_test "16. POST /tasks/{task_gid}/removeDependencies - Remove dependencies"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/tasks/$TASK_GID/removeDependencies" \
    -H "Content-Type: application/json" \
    -d "{\"data\":{\"dependencies\":[\"$TASK2_GID\"]}}")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Remove dependencies"

# ==================== 17. POST /tasks/{task_gid}/setParent ====================
log_test "17. POST /tasks/{task_gid}/setParent - Set parent"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/tasks/$SUBTASK_GID/setParent" \
    -H "Content-Type: application/json" \
    -d "{\"data\":{\"parent\":\"$TASK2_GID\"}}")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Set parent"

# ==================== 18. POST /tasks/{task_gid}/duplicate ====================
log_test "18. POST /tasks/{task_gid}/duplicate - Duplicate task"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/tasks/$TASK_GID/duplicate" \
    -H "Content-Type: application/json" \
    -d "{\"data\":{\"name\":\"Duplicated Task $TIMESTAMP\",\"include\":\"notes,dates\"}}")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "201" "$STATUS" "Duplicate task"

# ==================== 19. GET /tasks/{task_gid}/projects ====================
log_test "19. GET /tasks/{task_gid}/projects - Get task projects"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/tasks/$TASK_GID/projects?limit=10")
STATUS=$(echo "$RESPONSE" | tail -n1)
check_status "200" "$STATUS" "Get task projects"

# ==================== CLEANUP: Delete tasks ====================
log_test "CLEANUP: Delete test tasks"
curl -s -X DELETE "$BASE_URL/tasks/$TASK_GID" > /dev/null
curl -s -X DELETE "$BASE_URL/tasks/$TASK2_GID" > /dev/null
curl -s -X DELETE "$BASE_URL/tasks/$SUBTASK_GID" > /dev/null 2>&1
echo "Cleanup complete"
PASSED=$((PASSED + 1))

# ==================== SUMMARY ====================
echo -e "\n${YELLOW}╔════════════════════════════════════════════════════════════╗${NC}"
echo -e "${YELLOW}║                    TEST SUMMARY                             ║${NC}"
echo -e "${YELLOW}╚════════════════════════════════════════════════════════════╝${NC}"
TOTAL=$((PASSED + FAILED))
echo -e "Total Tests: ${TOTAL}"
echo -e "${GREEN}Passed: ${PASSED}${NC}"
echo -e "${RED}Failed: ${FAILED}${NC}"

if [ $FAILED -gt 0 ]; then
    echo -e "\n${RED}Some tests failed!${NC}"
    exit 1
else
    echo -e "\n${GREEN}All 19 Task API endpoints working correctly!${NC}"
fi
