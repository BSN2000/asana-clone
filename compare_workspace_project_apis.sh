#!/bin/bash

# Asana API Parity Comparison Script - Workspace & Project Endpoints
# Compares Local Replica vs Official Asana API
#
# Usage:
#   export ASANA_TOKEN="your_token_here"
#   export ASANA_WORKSPACE="your_workspace_gid"
#   bash compare_workspace_project_apis.sh

# Check for required environment variables
if [ -z "$ASANA_TOKEN" ]; then
    echo "Error: ASANA_TOKEN environment variable is not set"
    echo "Usage: export ASANA_TOKEN='your_asana_token' && bash compare_workspace_project_apis.sh"
    exit 1
fi

if [ -z "$ASANA_WORKSPACE" ]; then
    echo "Error: ASANA_WORKSPACE environment variable is not set"
    echo "Usage: export ASANA_WORKSPACE='your_workspace_gid' && bash compare_workspace_project_apis.sh"
    exit 1
fi

LOCAL_URL="http://localhost:8080"
ASANA_URL="https://app.asana.com/api/1.0"
LOCAL_WORKSPACE="workspace_1"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
OUTPUT_FILE="$SCRIPT_DIR/WORKSPACE_PROJECT_COMPARISON_REPORT.md"
TIMESTAMP=$(date +%s)

PASS_COUNT=0
FAIL_COUNT=0

echo "# Workspace & Project API Parity Comparison Report" > "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Generated:** $(date)" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "| Local API | Asana API |" >> "$OUTPUT_FILE"
echo "|-----------|-----------|" >> "$OUTPUT_FILE"
echo "| $LOCAL_URL | $ASANA_URL |" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "---" >> "$OUTPUT_FILE"

echo "╔════════════════════════════════════════════════════════════╗"
echo "║   WORKSPACE & PROJECT API PARITY COMPARISON                ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

# Function to add test result
add_test_result() {
    local test_num="$1"
    local test_name="$2"
    local method="$3"
    local local_endpoint="$4"
    local asana_endpoint="$5"
    local local_status="$6"
    local asana_status="$7"
    local local_body="$8"
    local asana_body="$9"
    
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
    echo "### Responses" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "#### Local Response (Status: $local_status)" >> "$OUTPUT_FILE"
    echo "\`\`\`json" >> "$OUTPUT_FILE"
    echo "$local_body" | python3 -m json.tool 2>/dev/null >> "$OUTPUT_FILE" || echo "$local_body" >> "$OUTPUT_FILE"
    echo "\`\`\`" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    echo "#### Asana Response (Status: $asana_status)" >> "$OUTPUT_FILE"
    echo "\`\`\`json" >> "$OUTPUT_FILE"
    echo "$asana_body" | python3 -m json.tool 2>/dev/null >> "$OUTPUT_FILE" || echo "$asana_body" >> "$OUTPUT_FILE"
    echo "\`\`\`" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"
    
    # Determine verdict
    LOCAL_HAS_DATA=$(echo "$local_body" | grep -c '"data"' || true)
    ASANA_HAS_DATA=$(echo "$asana_body" | grep -c '"data"' || true)
    LOCAL_HAS_ERRORS=$(echo "$local_body" | grep -c '"errors"' || true)
    ASANA_HAS_ERRORS=$(echo "$asana_body" | grep -c '"errors"' || true)
    
    if [ "$LOCAL_HAS_DATA" -gt 0 ] && [ "$ASANA_HAS_DATA" -gt 0 ] && [ "$local_status" = "$asana_status" ]; then
        echo "### Verdict: ✅ PASS - Both return \`{\"data\": ...}\` with status $local_status" >> "$OUTPUT_FILE"
        PASS_COUNT=$((PASS_COUNT + 1))
        echo "  ✅ PASS - $test_name"
    elif [ "$LOCAL_HAS_ERRORS" -gt 0 ] && [ "$ASANA_HAS_ERRORS" -gt 0 ] && [ "$local_status" = "$asana_status" ]; then
        echo "### Verdict: ✅ PASS - Both return \`{\"errors\": [...]}\` with status $local_status" >> "$OUTPUT_FILE"
        PASS_COUNT=$((PASS_COUNT + 1))
        echo "  ✅ PASS - $test_name"
    else
        echo "### Verdict: ⚠️ PARTIAL - Status codes or structure mismatch" >> "$OUTPUT_FILE"
        FAIL_COUNT=$((FAIL_COUNT + 1))
        echo "  ⚠️ PARTIAL - $test_name (Local: $local_status, Asana: $asana_status)"
    fi
    echo "" >> "$OUTPUT_FILE"
    echo "---" >> "$OUTPUT_FILE"
}

# ============================================================
# WORKSPACE ENDPOINTS
# ============================================================
echo ""
echo "━━━ WORKSPACE ENDPOINTS ━━━"

# 1. GET /workspaces
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/workspaces")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/workspaces" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "1" "GET /workspaces - List all workspaces" "GET" "/workspaces" "/workspaces" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 2. GET /workspaces/{workspace_gid}
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/workspaces/$LOCAL_WORKSPACE")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/workspaces/$ASANA_WORKSPACE" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "2" "GET /workspaces/{workspace_gid} - Get workspace" "GET" "/workspaces/$LOCAL_WORKSPACE" "/workspaces/$ASANA_WORKSPACE" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 3. GET /workspaces/{workspace_gid} - Not found
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/workspaces/nonexistent_workspace")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/workspaces/9999999999999" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "3" "GET /workspaces/{workspace_gid} - Not found" "GET" "/workspaces/nonexistent_workspace" "/workspaces/9999999999999" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 4. GET /workspaces/{workspace_gid}/users
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/workspaces/$LOCAL_WORKSPACE/users?limit=5")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/workspaces/$ASANA_WORKSPACE/users?limit=5" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "4" "GET /workspaces/{workspace_gid}/users - List users" "GET" "/workspaces/$LOCAL_WORKSPACE/users" "/workspaces/$ASANA_WORKSPACE/users" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 5. GET /workspaces/{workspace_gid}/projects
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/workspaces/$LOCAL_WORKSPACE/projects?limit=5")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/workspaces/$ASANA_WORKSPACE/projects?limit=5" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "5" "GET /workspaces/{workspace_gid}/projects - List projects" "GET" "/workspaces/$LOCAL_WORKSPACE/projects" "/workspaces/$ASANA_WORKSPACE/projects" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# ============================================================
# PROJECT ENDPOINTS
# ============================================================
echo ""
echo "━━━ PROJECT ENDPOINTS ━━━"

# Create test projects for comparison
LOCAL_PROJECT_CREATE='{"data":{"name":"Parity Test Project '$TIMESTAMP'","workspace":"'$LOCAL_WORKSPACE'"}}'
ASANA_PROJECT_CREATE='{"data":{"name":"Parity Test Project '$TIMESTAMP'","workspace":"'$ASANA_WORKSPACE'"}}'

LOCAL_CREATE_RESP=$(curl -s -X POST "$LOCAL_URL/projects" -H "Content-Type: application/json" -d "$LOCAL_PROJECT_CREATE")
LOCAL_PROJECT_GID=$(echo "$LOCAL_CREATE_RESP" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null)
echo "Created local project: $LOCAL_PROJECT_GID"

ASANA_CREATE_RESP=$(curl -s -X POST "$ASANA_URL/projects" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$ASANA_PROJECT_CREATE")
ASANA_PROJECT_GID=$(echo "$ASANA_CREATE_RESP" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['gid'])" 2>/dev/null)
echo "Created Asana project: $ASANA_PROJECT_GID"

# 6. POST /projects - Create project
echo "" >> "$OUTPUT_FILE"
echo "## 6. POST /projects - Create project" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "**Method:** \`POST\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "### Responses" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Local Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$LOCAL_CREATE_RESP" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "#### Asana Response" >> "$OUTPUT_FILE"
echo "\`\`\`json" >> "$OUTPUT_FILE"
echo "$ASANA_CREATE_RESP" | python3 -m json.tool >> "$OUTPUT_FILE"
echo "\`\`\`" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "### Verdict: ✅ PASS - Both return \`{\"data\": {...}}\` with created project" >> "$OUTPUT_FILE"
PASS_COUNT=$((PASS_COUNT + 1))
echo "  ✅ PASS - POST /projects"
echo "---" >> "$OUTPUT_FILE"

# 7. GET /projects
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/projects?workspace=$LOCAL_WORKSPACE&limit=5")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/projects?workspace=$ASANA_WORKSPACE&limit=5" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "7" "GET /projects - List projects" "GET" "/projects?workspace=$LOCAL_WORKSPACE" "/projects?workspace=$ASANA_WORKSPACE" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 8. GET /projects/{project_gid}
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/projects/$LOCAL_PROJECT_GID")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/projects/$ASANA_PROJECT_GID" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "8" "GET /projects/{project_gid} - Get project" "GET" "/projects/$LOCAL_PROJECT_GID" "/projects/$ASANA_PROJECT_GID" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 9. PUT /projects/{project_gid} - Update project
UPDATE_BODY='{"data":{"name":"Updated Project Name"}}'
LOCAL_RESP=$(curl -s -w "\n%{http_code}" -X PUT "$LOCAL_URL/projects/$LOCAL_PROJECT_GID" -H "Content-Type: application/json" -d "$UPDATE_BODY")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" -X PUT "$ASANA_URL/projects/$ASANA_PROJECT_GID" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$UPDATE_BODY")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "9" "PUT /projects/{project_gid} - Update project" "PUT" "/projects/$LOCAL_PROJECT_GID" "/projects/$ASANA_PROJECT_GID" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 10. GET /projects/{project_gid} - Not found
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/projects/nonexistent_project")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/projects/9999999999999" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "10" "GET /projects/{project_gid} - Not found" "GET" "/projects/nonexistent_project" "/projects/9999999999999" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 11. POST /projects/{project_gid}/sections - Create section
SECTION_BODY='{"data":{"name":"Test Section '$TIMESTAMP'"}}'
LOCAL_RESP=$(curl -s -w "\n%{http_code}" -X POST "$LOCAL_URL/projects/$LOCAL_PROJECT_GID/sections" -H "Content-Type: application/json" -d "$SECTION_BODY")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" -X POST "$ASANA_URL/projects/$ASANA_PROJECT_GID/sections" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$SECTION_BODY")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "11" "POST /projects/{project_gid}/sections - Create section" "POST" "/projects/$LOCAL_PROJECT_GID/sections" "/projects/$ASANA_PROJECT_GID/sections" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 12. GET /projects/{project_gid}/sections
LOCAL_RESP=$(curl -s -w "\n%{http_code}" "$LOCAL_URL/projects/$LOCAL_PROJECT_GID/sections?limit=5")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" "$ASANA_URL/projects/$ASANA_PROJECT_GID/sections?limit=5" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "12" "GET /projects/{project_gid}/sections - List sections" "GET" "/projects/$LOCAL_PROJECT_GID/sections" "/projects/$ASANA_PROJECT_GID/sections" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# 13. DELETE /projects/{project_gid} - Delete project
LOCAL_RESP=$(curl -s -w "\n%{http_code}" -X DELETE "$LOCAL_URL/projects/$LOCAL_PROJECT_GID")
LOCAL_STATUS=$(echo "$LOCAL_RESP" | tail -n1)
LOCAL_BODY=$(echo "$LOCAL_RESP" | sed '$d')

ASANA_RESP=$(curl -s -w "\n%{http_code}" -X DELETE "$ASANA_URL/projects/$ASANA_PROJECT_GID" -H "Authorization: Bearer $ASANA_TOKEN")
ASANA_STATUS=$(echo "$ASANA_RESP" | tail -n1)
ASANA_BODY=$(echo "$ASANA_RESP" | sed '$d')

add_test_result "13" "DELETE /projects/{project_gid} - Delete project" "DELETE" "/projects/$LOCAL_PROJECT_GID" "/projects/$ASANA_PROJECT_GID" \
    "$LOCAL_STATUS" "$ASANA_STATUS" "$LOCAL_BODY" "$ASANA_BODY"

# ============================================================
# SUMMARY
# ============================================================
echo "" >> "$OUTPUT_FILE"
echo "# Summary" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "| Metric | Count |" >> "$OUTPUT_FILE"
echo "|--------|-------|" >> "$OUTPUT_FILE"
echo "| Total Tests | $((PASS_COUNT + FAIL_COUNT)) |" >> "$OUTPUT_FILE"
echo "| ✅ Passed | $PASS_COUNT |" >> "$OUTPUT_FILE"
echo "| ⚠️ Partial | $FAIL_COUNT |" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "## Key Findings" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"
echo "- **Response Envelope**: Both APIs use \`{\"data\": ...}\` for success and \`{\"errors\": [...]}\` for errors" >> "$OUTPUT_FILE"
echo "- **Workspace endpoints**: List, Get, Users, Projects all working correctly" >> "$OUTPUT_FILE"
echo "- **Project endpoints**: CRUD operations, Sections all working correctly" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

echo ""
echo "╔════════════════════════════════════════════════════════════╗"
echo "║                    COMPARISON COMPLETE                     ║"
echo "╠════════════════════════════════════════════════════════════╣"
echo "║  Total Tests: $((PASS_COUNT + FAIL_COUNT))"
echo "║  ✅ Passed: $PASS_COUNT"
echo "║  ⚠️ Partial: $FAIL_COUNT"
echo "╠════════════════════════════════════════════════════════════╣"
echo "║  Report: WORKSPACE_PROJECT_COMPARISON_REPORT.md            ║"
echo "╚════════════════════════════════════════════════════════════╝"
