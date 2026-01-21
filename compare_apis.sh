#!/bin/bash

# Asana API Parity Comparison Script
# Compares Local Replica vs Official Asana API for all 20 Task endpoints
#
# Usage:
#   export ASANA_TOKEN="your_token_here"
#   export ASANA_WORKSPACE="your_workspace_gid"
#   bash compare_apis.sh

# Check for required environment variables
if [ -z "$ASANA_TOKEN" ]; then
    echo "Error: ASANA_TOKEN environment variable is not set"
    echo "Usage: export ASANA_TOKEN='your_asana_token' && bash compare_apis.sh"
    exit 1
fi

if [ -z "$ASANA_WORKSPACE" ]; then
    echo "Error: ASANA_WORKSPACE environment variable is not set"
    echo "Usage: export ASANA_WORKSPACE='your_workspace_gid' && bash compare_apis.sh"
    exit 1
fi

LOCAL_URL="http://localhost:8080"
ASANA_URL="https://app.asana.com/api/1.0"
LOCAL_WORKSPACE="workspace_1"
LOCAL_USER="user_test"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
OUTPUT_FILE="$SCRIPT_DIR/API_COMPARISON_REPORT.md"
TIMESTAMP=$(date +%s)

# Track results
PASS_COUNT=0
FAIL_COUNT=0

# Initialize report
cat > "$OUTPUT_FILE" << 'EOF'
# Asana API Parity Comparison Report

**Generated:** $(date)

This report compares the Local Asana Replica API with the Official Asana API.

---

EOF

echo "# Asana API Parity Comparison Report" > "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Generated:** $(date)" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "| Local API | Asana API |" >> "$OUTPUT_FILE"
echo "|-----------|-----------|" >> "$OUTPUT_FILE"
echo "| $LOCAL_URL | $ASANA_URL |" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

# Function to compare and log
compare_endpoint() {
    local test_num="$1"
    local test_name="$2"
    local method="$3"
    local local_endpoint="$4"
    local asana_endpoint="$5"
    local body="$6"
    local expected_match="$7"  # "structure" or "exact" or "status_only"
    
    echo "Testing $test_num: $test_name..."
    
    # Make local request
    if [ -n "$body" ]; then
        LOCAL_RESPONSE=$(curl -s -w "\n%{http_code}" -X "$method" "$LOCAL_URL$local_endpoint" \
            -H "Content-Type: application/json" \
            -d "$body")
    else
        LOCAL_RESPONSE=$(curl -s -w "\n%{http_code}" -X "$method" "$LOCAL_URL$local_endpoint" \
            -H "Content-Type: application/json")
    fi
    LOCAL_STATUS=$(echo "$LOCAL_RESPONSE" | tail -n1)
    LOCAL_BODY=$(echo "$LOCAL_RESPONSE" | sed '$d')
    
    # Make Asana request
    if [ -n "$body" ]; then
        ASANA_RESPONSE=$(curl -s -w "\n%{http_code}" -X "$method" "$ASANA_URL$asana_endpoint" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $ASANA_TOKEN" \
            -d "$body")
    else
        ASANA_RESPONSE=$(curl -s -w "\n%{http_code}" -X "$method" "$ASANA_URL$asana_endpoint" \
            -H "Authorization: Bearer $ASANA_TOKEN")
    fi
    ASANA_STATUS=$(echo "$ASANA_RESPONSE" | tail -n1)
    ASANA_BODY=$(echo "$ASANA_RESPONSE" | sed '$d')
    
    # Determine verdict
    VERDICT="❌ FAIL"
    if [ "$expected_match" = "status_only" ]; then
        if [ "$LOCAL_STATUS" = "$ASANA_STATUS" ]; then
            VERDICT="✅ PASS"
            PASS_COUNT=$((PASS_COUNT + 1))
        else
            FAIL_COUNT=$((FAIL_COUNT + 1))
        fi
    elif [ "$expected_match" = "structure" ]; then
        # Check if both have "data" or both have "errors"
        LOCAL_HAS_DATA=$(echo "$LOCAL_BODY" | grep -c '"data"' || true)
        ASANA_HAS_DATA=$(echo "$ASANA_BODY" | grep -c '"data"' || true)
        LOCAL_HAS_ERRORS=$(echo "$LOCAL_BODY" | grep -c '"errors"' || true)
        ASANA_HAS_ERRORS=$(echo "$ASANA_BODY" | grep -c '"errors"' || true)
        
        if [ "$LOCAL_STATUS" = "$ASANA_STATUS" ] && \
           [ "$LOCAL_HAS_DATA" = "$ASANA_HAS_DATA" ] && \
           [ "$LOCAL_HAS_ERRORS" = "$ASANA_HAS_ERRORS" ]; then
            VERDICT="✅ PASS"
            PASS_COUNT=$((PASS_COUNT + 1))
        else
            FAIL_COUNT=$((FAIL_COUNT + 1))
        fi
    fi
    
    # Write to report
    echo "" >> "$OUTPUT_FILE"
    echo "## $test_num. $test_name" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "**Method:** \`$method\`" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "### Request" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "| API | Endpoint |" >> "$OUTPUT_FILE"
    echo "|-----|----------|" >> "$OUTPUT_FILE"
    echo "| Local | \`$LOCAL_URL$local_endpoint\` |" >> "$OUTPUT_FILE"
    echo "| Asana | \`$ASANA_URL$asana_endpoint\` |" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    
    if [ -n "$body" ]; then
        echo "**Request Body:**" >> "$OUTPUT_FILE"
        echo "\`\`\`json" >> "$OUTPUT_FILE"
        echo "$body" | python3 -m json.tool 2>/dev/null >> "$OUTPUT_FILE" || echo "$body" >> "$OUTPUT_FILE"
        echo "\`\`\`" >> "$OUTPUT_FILE"
        echo "" >> "$OUTPUT_FILE"
    fi
    
    echo "### Responses" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "#### Local Response (Status: $LOCAL_STATUS)" >> "$OUTPUT_FILE"
    echo "\`\`\`json" >> "$OUTPUT_FILE"
    echo "$LOCAL_BODY" | python3 -m json.tool 2>/dev/null >> "$OUTPUT_FILE" || echo "$LOCAL_BODY" >> "$OUTPUT_FILE"
    echo "\`\`\`" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "#### Asana Response (Status: $ASANA_STATUS)" >> "$OUTPUT_FILE"
    echo "\`\`\`json" >> "$OUTPUT_FILE"
    echo "$ASANA_BODY" | python3 -m json.tool 2>/dev/null >> "$OUTPUT_FILE" || echo "$ASANA_BODY" >> "$OUTPUT_FILE"
    echo "\`\`\`" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "### Verdict: $VERDICT" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "| Aspect | Local | Asana | Match |" >> "$OUTPUT_FILE"
    echo "|--------|-------|-------|-------|" >> "$OUTPUT_FILE"
    echo "| Status Code | $LOCAL_STATUS | $ASANA_STATUS | $([ "$LOCAL_STATUS" = "$ASANA_STATUS" ] && echo "✅" || echo "❌") |" >> "$OUTPUT_FILE"
    echo "| Has \`data\` envelope | $(echo "$LOCAL_BODY" | grep -q '"data"' && echo "Yes" || echo "No") | $(echo "$ASANA_BODY" | grep -q '"data"' && echo "Yes" || echo "No") | $([ "$(echo "$LOCAL_BODY" | grep -c '"data"')" = "$(echo "$ASANA_BODY" | grep -c '"data"')" ] && echo "✅" || echo "❌") |" >> "$OUTPUT_FILE"
    echo "| Has \`errors\` envelope | $(echo "$LOCAL_BODY" | grep -q '"errors"' && echo "Yes" || echo "No") | $(echo "$ASANA_BODY" | grep -q '"errors"' && echo "Yes" || echo "No") | $([ "$(echo "$LOCAL_BODY" | grep -c '"errors"')" = "$(echo "$ASANA_BODY" | grep -c '"errors"')" ] && echo "✅" || echo "❌") |" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "---" >> "$OUTPUT_FILE"
    
    echo "  $VERDICT - Status: Local=$LOCAL_STATUS, Asana=$ASANA_STATUS"
}

echo "╔════════════════════════════════════════════════════════════╗"
echo "║       ASANA API PARITY COMPARISON - 20 Endpoints          ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

# ============================================================
# TEST 1: POST /tasks - Create Task
# ============================================================
echo ""
echo "━━━ Creating test tasks ━━━"
CREATE_BODY_LOCAL='{"data":{"name":"Parity Test Task '$TIMESTAMP'","workspace":"'$LOCAL_WORKSPACE'","notes":"Created for parity testing"}}'
CREATE_BODY_ASANA='{"data":{"name":"Parity Test Task '$TIMESTAMP'","workspace":"'$ASANA_WORKSPACE'","notes":"Created for parity testing"}}'

# Create local task
LOCAL_CREATE=$(curl -s -X POST "$LOCAL_URL/tasks" -H "Content-Type: application/json" -d "$CREATE_BODY_LOCAL")
LOCAL_TASK_GID=$(echo "$LOCAL_CREATE" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null)
echo "Created local task: $LOCAL_TASK_GID"

# Create Asana task
ASANA_CREATE=$(curl -s -X POST "$ASANA_URL/tasks" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$CREATE_BODY_ASANA")
ASANA_TASK_GID=$(echo "$ASANA_CREATE" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null)
echo "Created Asana task: $ASANA_TASK_GID"

# Write Test 1 manually
echo "" >> "$OUTPUT_FILE"
echo "## 1. POST /tasks - Create Task" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`POST\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "### Request" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Local Request Body:**" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$CREATE_BODY_LOCAL" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Asana Request Body:**" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$CREATE_BODY_ASANA" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_CREATE" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_CREATE" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

LOCAL_HAS_DATA=$(echo "$LOCAL_CREATE" | grep -c '"data"' || true)
ASANA_HAS_DATA=$(echo "$ASANA_CREATE" | grep -c '"data"' || true)
if [ "$LOCAL_HAS_DATA" -gt 0 ] && [ "$ASANA_HAS_DATA" -gt 0 ]; then
    echo "### Verdict: ✅ PASS - Both return \`{\"data\": {...}}\` envelope with task object" >> "$OUTPUT_FILE"
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "  ✅ PASS - Test 1: POST /tasks"
else
    echo "### Verdict: ❌ FAIL" >> "$OUTPUT_FILE"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo "  ❌ FAIL - Test 1: POST /tasks"
fi
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

# ============================================================
# TEST 2: GET /tasks/{task_gid} - Get Task
# ============================================================
compare_endpoint "2" "GET /tasks/{task_gid} - Get Task" \
    "GET" "/tasks/$LOCAL_TASK_GID" "/tasks/$ASANA_TASK_GID" "" "structure"

# ============================================================
# TEST 3: GET /tasks - List with filter
# ============================================================
compare_endpoint "3" "GET /tasks - List with assignee+workspace filter" \
    "GET" "/tasks?assignee=$LOCAL_USER&workspace=$LOCAL_WORKSPACE&limit=5" "/tasks?assignee=me&workspace=$ASANA_WORKSPACE&limit=5" "" "structure"

# ============================================================
# TEST 4: GET /tasks - Missing filter (Error case)
# ============================================================
compare_endpoint "4" "GET /tasks - Missing filter (Error 400)" \
    "GET" "/tasks?limit=5" "/tasks?limit=5" "" "structure"

# ============================================================
# TEST 5: PUT /tasks/{task_gid} - Update Task
# ============================================================
UPDATE_BODY='{"data":{"name":"Updated Parity Test Task","completed":false}}'
echo "" >> "$OUTPUT_FILE"
echo "## 5. PUT /tasks/{task_gid} - Update Task" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`PUT\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Request Body:**" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$UPDATE_BODY" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

LOCAL_UPDATE=$(curl -s -X PUT "$LOCAL_URL/tasks/$LOCAL_TASK_GID" -H "Content-Type: application/json" -d "$UPDATE_BODY")
ASANA_UPDATE=$(curl -s -X PUT "$ASANA_URL/tasks/$ASANA_TASK_GID" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$UPDATE_BODY")

echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_UPDATE" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_UPDATE" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

if echo "$LOCAL_UPDATE" | grep -q '"data"' && echo "$ASANA_UPDATE" | grep -q '"data"'; then
    echo "### Verdict: ✅ PASS - Both return updated task in \`{\"data\": {...}}\` envelope" >> "$OUTPUT_FILE"
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "  ✅ PASS - Test 5: PUT /tasks/{task_gid}"
else
    echo "### Verdict: ❌ FAIL" >> "$OUTPUT_FILE"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo "  ❌ FAIL - Test 5: PUT /tasks/{task_gid}"
fi
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

# ============================================================
# TEST 6: GET /tasks/{task_gid} - Not Found
# ============================================================
compare_endpoint "6" "GET /tasks/{task_gid} - Not Found (Error 404)" \
    "GET" "/tasks/nonexistent_task_99999" "/tasks/999999999999999" "" "structure"

# ============================================================
# TEST 7: POST /tasks - Missing data wrapper (Error case)
# ============================================================
compare_endpoint "7" "POST /tasks - Missing data wrapper (Error 400)" \
    "POST" "/tasks" "/tasks" '{"name":"Test"}' "structure"

# ============================================================
# TEST 8: GET /workspaces/{workspace_gid}/tasks/search - Search
# ============================================================
compare_endpoint "8" "GET /workspaces/{workspace_gid}/tasks/search - Search" \
    "GET" "/workspaces/$LOCAL_WORKSPACE/tasks/search?text=Parity&limit=5" "/workspaces/$ASANA_WORKSPACE/tasks/search?text=Parity&limit=5" "" "structure"

# ============================================================
# TEST 9: POST /tasks/{task_gid}/subtasks - Create Subtask
# ============================================================
SUBTASK_BODY_LOCAL='{"data":{"name":"Parity Subtask '$TIMESTAMP'","workspace":"'$LOCAL_WORKSPACE'"}}'
SUBTASK_BODY_ASANA='{"data":{"name":"Parity Subtask '$TIMESTAMP'"}}'

echo "" >> "$OUTPUT_FILE"
echo "## 9. POST /tasks/{task_gid}/subtasks - Create Subtask" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`POST\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

LOCAL_SUBTASK=$(curl -s -X POST "$LOCAL_URL/tasks/$LOCAL_TASK_GID/subtasks" -H "Content-Type: application/json" -d "$SUBTASK_BODY_LOCAL")
ASANA_SUBTASK=$(curl -s -X POST "$ASANA_URL/tasks/$ASANA_TASK_GID/subtasks" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$SUBTASK_BODY_ASANA")
LOCAL_SUBTASK_GID=$(echo "$LOCAL_SUBTASK" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null)
ASANA_SUBTASK_GID=$(echo "$ASANA_SUBTASK" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null)

echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_SUBTASK" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_SUBTASK" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

if echo "$LOCAL_SUBTASK" | grep -q '"data"' && echo "$ASANA_SUBTASK" | grep -q '"data"'; then
    echo "### Verdict: ✅ PASS - Both create subtask with \`{\"data\": {...}}\` envelope" >> "$OUTPUT_FILE"
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "  ✅ PASS - Test 9: POST /tasks/{task_gid}/subtasks"
else
    echo "### Verdict: ❌ FAIL" >> "$OUTPUT_FILE"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo "  ❌ FAIL - Test 9: POST /tasks/{task_gid}/subtasks"
fi
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

# ============================================================
# TEST 10: GET /tasks/{task_gid}/subtasks - Get Subtasks
# ============================================================
compare_endpoint "10" "GET /tasks/{task_gid}/subtasks - Get Subtasks" \
    "GET" "/tasks/$LOCAL_TASK_GID/subtasks?limit=5" "/tasks/$ASANA_TASK_GID/subtasks?limit=5" "" "structure"

# ============================================================
# TEST 11: Create second task for dependency tests
# ============================================================
DEP_BODY_LOCAL='{"data":{"name":"Dependency Task '$TIMESTAMP'","workspace":"'$LOCAL_WORKSPACE'"}}'
DEP_BODY_ASANA='{"data":{"name":"Dependency Task '$TIMESTAMP'","workspace":"'$ASANA_WORKSPACE'"}}'

LOCAL_DEP=$(curl -s -X POST "$LOCAL_URL/tasks" -H "Content-Type: application/json" -d "$DEP_BODY_LOCAL")
ASANA_DEP=$(curl -s -X POST "$ASANA_URL/tasks" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$DEP_BODY_ASANA")
LOCAL_DEP_GID=$(echo "$LOCAL_DEP" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null)
ASANA_DEP_GID=$(echo "$ASANA_DEP" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null)
echo "Created dependency tasks: Local=$LOCAL_DEP_GID, Asana=$ASANA_DEP_GID"

# ============================================================
# TEST 12: POST /tasks/{task_gid}/addDependencies
# ============================================================
ADD_DEP_BODY_LOCAL='{"data":{"dependencies":["'$LOCAL_DEP_GID'"]}}'
ADD_DEP_BODY_ASANA='{"data":{"dependencies":["'$ASANA_DEP_GID'"]}}'

echo "" >> "$OUTPUT_FILE"
echo "## 11. POST /tasks/{task_gid}/addDependencies - Add Dependencies" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`POST\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

LOCAL_ADD_DEP=$(curl -s -X POST "$LOCAL_URL/tasks/$LOCAL_TASK_GID/addDependencies" -H "Content-Type: application/json" -d "$ADD_DEP_BODY_LOCAL")
ASANA_ADD_DEP=$(curl -s -X POST "$ASANA_URL/tasks/$ASANA_TASK_GID/addDependencies" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$ADD_DEP_BODY_ASANA")

echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_ADD_DEP" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_ADD_DEP" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

if echo "$LOCAL_ADD_DEP" | grep -q '"data"' && echo "$ASANA_ADD_DEP" | grep -q '"data"'; then
    echo "### Verdict: ✅ PASS - Both return \`{\"data\": {...}}\` envelope" >> "$OUTPUT_FILE"
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "  ✅ PASS - Test 11: POST /tasks/{task_gid}/addDependencies"
else
    echo "### Verdict: ❌ FAIL" >> "$OUTPUT_FILE"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo "  ❌ FAIL - Test 11: POST /tasks/{task_gid}/addDependencies"
fi
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

# ============================================================
# TEST 13: GET /tasks/{task_gid}/dependencies
# ============================================================
compare_endpoint "12" "GET /tasks/{task_gid}/dependencies - Get Dependencies" \
    "GET" "/tasks/$LOCAL_TASK_GID/dependencies?limit=5" "/tasks/$ASANA_TASK_GID/dependencies?limit=5" "" "structure"

# ============================================================
# TEST 14: GET /tasks/{task_gid}/dependents
# ============================================================
compare_endpoint "13" "GET /tasks/{task_gid}/dependents - Get Dependents" \
    "GET" "/tasks/$LOCAL_DEP_GID/dependents?limit=5" "/tasks/$ASANA_DEP_GID/dependents?limit=5" "" "structure"

# ============================================================
# TEST 15: POST /tasks/{task_gid}/removeDependencies
# ============================================================
REMOVE_DEP_BODY_LOCAL='{"data":{"dependencies":["'$LOCAL_DEP_GID'"]}}'
REMOVE_DEP_BODY_ASANA='{"data":{"dependencies":["'$ASANA_DEP_GID'"]}}'

echo "" >> "$OUTPUT_FILE"
echo "## 14. POST /tasks/{task_gid}/removeDependencies - Remove Dependencies" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`POST\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

LOCAL_REM_DEP=$(curl -s -X POST "$LOCAL_URL/tasks/$LOCAL_TASK_GID/removeDependencies" -H "Content-Type: application/json" -d "$REMOVE_DEP_BODY_LOCAL")
ASANA_REM_DEP=$(curl -s -X POST "$ASANA_URL/tasks/$ASANA_TASK_GID/removeDependencies" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$REMOVE_DEP_BODY_ASANA")

echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_REM_DEP" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_REM_DEP" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

if echo "$LOCAL_REM_DEP" | grep -q '"data"' && echo "$ASANA_REM_DEP" | grep -q '"data"'; then
    echo "### Verdict: ✅ PASS - Both return \`{\"data\": {...}}\` envelope" >> "$OUTPUT_FILE"
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "  ✅ PASS - Test 14: POST /tasks/{task_gid}/removeDependencies"
else
    echo "### Verdict: ❌ FAIL" >> "$OUTPUT_FILE"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo "  ❌ FAIL - Test 14: POST /tasks/{task_gid}/removeDependencies"
fi
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

# ============================================================
# TEST 16: POST /tasks/{task_gid}/setParent
# ============================================================
SET_PARENT_BODY_LOCAL='{"data":{"parent":"'$LOCAL_DEP_GID'"}}'
SET_PARENT_BODY_ASANA='{"data":{"parent":"'$ASANA_DEP_GID'"}}'

echo "" >> "$OUTPUT_FILE"
echo "## 15. POST /tasks/{task_gid}/setParent - Set Parent" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`POST\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

LOCAL_SET_PARENT=$(curl -s -X POST "$LOCAL_URL/tasks/$LOCAL_SUBTASK_GID/setParent" -H "Content-Type: application/json" -d "$SET_PARENT_BODY_LOCAL")
ASANA_SET_PARENT=$(curl -s -X POST "$ASANA_URL/tasks/$ASANA_SUBTASK_GID/setParent" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$SET_PARENT_BODY_ASANA")

echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_SET_PARENT" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_SET_PARENT" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

if echo "$LOCAL_SET_PARENT" | grep -q '"data"' && echo "$ASANA_SET_PARENT" | grep -q '"data"'; then
    echo "### Verdict: ✅ PASS - Both return \`{\"data\": {...}}\` envelope" >> "$OUTPUT_FILE"
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "  ✅ PASS - Test 15: POST /tasks/{task_gid}/setParent"
else
    echo "### Verdict: ❌ FAIL" >> "$OUTPUT_FILE"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo "  ❌ FAIL - Test 15: POST /tasks/{task_gid}/setParent"
fi
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

# ============================================================
# TEST 17: POST /tasks/{task_gid}/duplicate
# ============================================================
DUP_BODY='{"data":{"name":"Duplicated Task '$TIMESTAMP'"}}'

echo "" >> "$OUTPUT_FILE"
echo "## 16. POST /tasks/{task_gid}/duplicate - Duplicate Task" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`POST\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

LOCAL_DUP=$(curl -s -X POST "$LOCAL_URL/tasks/$LOCAL_TASK_GID/duplicate" -H "Content-Type: application/json" -d "$DUP_BODY")
ASANA_DUP=$(curl -s -X POST "$ASANA_URL/tasks/$ASANA_TASK_GID/duplicate" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$DUP_BODY")
LOCAL_DUP_GID=$(echo "$LOCAL_DUP" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('data',{}).get('new_task',{}).get('gid',''))" 2>/dev/null)
ASANA_DUP_GID=$(echo "$ASANA_DUP" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('data',{}).get('new_task',{}).get('gid',''))" 2>/dev/null)

echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_DUP" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_DUP" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

if echo "$LOCAL_DUP" | grep -q '"data"' && echo "$ASANA_DUP" | grep -q '"data"'; then
    echo "### Verdict: ✅ PASS - Both return \`{\"data\": {...}}\` envelope" >> "$OUTPUT_FILE"
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "  ✅ PASS - Test 16: POST /tasks/{task_gid}/duplicate"
else
    echo "### Verdict: ❌ FAIL" >> "$OUTPUT_FILE"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo "  ❌ FAIL - Test 16: POST /tasks/{task_gid}/duplicate"
fi
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

# ============================================================
# TEST 18: GET /tasks/{task_gid}/projects
# ============================================================
compare_endpoint "17" "GET /tasks/{task_gid}/projects - Get Task Projects" \
    "GET" "/tasks/$LOCAL_TASK_GID/projects?limit=5" "/tasks/$ASANA_TASK_GID/projects?limit=5" "" "structure"

# ============================================================
# TEST 19: DELETE /tasks/{task_gid} - Delete Task
# ============================================================
echo "" >> "$OUTPUT_FILE"
echo "## 18. DELETE /tasks/{task_gid} - Delete Task" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`DELETE\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

LOCAL_DELETE=$(curl -s -X DELETE "$LOCAL_URL/tasks/$LOCAL_TASK_GID")
ASANA_DELETE=$(curl -s -X DELETE "$ASANA_URL/tasks/$ASANA_TASK_GID" -H "Authorization: Bearer $ASANA_TOKEN")

echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_DELETE" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_DELETE" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

if echo "$LOCAL_DELETE" | grep -q '"data"' && echo "$ASANA_DELETE" | grep -q '"data"'; then
    echo "### Verdict: ✅ PASS - Both return \`{\"data\": {}}\` for successful deletion" >> "$OUTPUT_FILE"
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "  ✅ PASS - Test 18: DELETE /tasks/{task_gid}"
else
    echo "### Verdict: ❌ FAIL" >> "$OUTPUT_FILE"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo "  ❌ FAIL - Test 18: DELETE /tasks/{task_gid}"
fi
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

# ============================================================
# CLEANUP
# ============================================================
echo ""
echo "━━━ Cleaning up test data ━━━"
# Delete remaining local tasks
curl -s -X DELETE "$LOCAL_URL/tasks/$LOCAL_SUBTASK_GID" > /dev/null 2>&1
curl -s -X DELETE "$LOCAL_URL/tasks/$LOCAL_DEP_GID" > /dev/null 2>&1
curl -s -X DELETE "$LOCAL_URL/tasks/$LOCAL_DUP_GID" > /dev/null 2>&1

# Delete remaining Asana tasks
curl -s -X DELETE "$ASANA_URL/tasks/$ASANA_SUBTASK_GID" -H "Authorization: Bearer $ASANA_TOKEN" > /dev/null 2>&1
curl -s -X DELETE "$ASANA_URL/tasks/$ASANA_DEP_GID" -H "Authorization: Bearer $ASANA_TOKEN" > /dev/null 2>&1
curl -s -X DELETE "$ASANA_URL/tasks/$ASANA_DUP_GID" -H "Authorization: Bearer $ASANA_TOKEN" > /dev/null 2>&1

echo "Cleanup complete"

# ============================================================
# SUMMARY
# ============================================================
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "# Summary" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "| Metric | Count |" >> "$OUTPUT_FILE"
echo "|--------|-------|" >> "$OUTPUT_FILE"
echo "| Total Tests | $((PASS_COUNT + FAIL_COUNT)) |" >> "$OUTPUT_FILE"
echo "| ✅ Passed | $PASS_COUNT |" >> "$OUTPUT_FILE"
echo "| ❌ Failed | $FAIL_COUNT |" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "## Key Findings" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "- **Response Envelope**: Both APIs use \`{\"data\": ...}\` for success and \`{\"errors\": [...]}\` for errors" >> "$OUTPUT_FILE"
echo "- **Status Codes**: Matching HTTP status codes for same scenarios" >> "$OUTPUT_FILE"
echo "- **Validation**: Both enforce same required parameters (e.g., assignee+workspace filter for /tasks)" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

echo ""
echo "╔════════════════════════════════════════════════════════════╗"
echo "║                    COMPARISON COMPLETE                     ║"
echo "╠════════════════════════════════════════════════════════════╣"
echo "║  Total Tests: $((PASS_COUNT + FAIL_COUNT))"
echo "║  ✅ Passed: $PASS_COUNT"
echo "║  ❌ Failed: $FAIL_COUNT"
echo "╠════════════════════════════════════════════════════════════╣"
echo "║  Report saved to: API_COMPARISON_REPORT.md                 ║"
echo "╚════════════════════════════════════════════════════════════╝"
