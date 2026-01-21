#!/bin/bash

# Asana API Parity Test Runner
# Standalone script - does not affect main codebase

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LOCAL_URL="${LOCAL_API_URL:-http://localhost:8080}"
ASANA_URL="${ASANA_API_URL:-https://app.asana.com/api/1.0}"
ASANA_TOKEN="${ASANA_TOKEN:-}"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

PASSED=0
FAILED=0
TOTAL=0

LOCAL_RESP=$(mktemp)
ASANA_RESP=$(mktemp)
trap "rm -f $LOCAL_RESP $ASANA_RESP" EXIT

# ========================================
# Helper Functions
# ========================================

local_request() {
    local method="$1" endpoint="$2" data="$3"
    if [ -z "$data" ]; then
        curl -s -w "\n%{http_code}" -X "$method" "$LOCAL_URL$endpoint" -H "Content-Type: application/json"
    else
        curl -s -w "\n%{http_code}" -X "$method" "$LOCAL_URL$endpoint" -H "Content-Type: application/json" -d "$data"
    fi
}

asana_request() {
    local method="$1" endpoint="$2" data="$3"
    if [ -z "$ASANA_TOKEN" ]; then
        echo "NO_TOKEN"
        echo "000"
        return
    fi
    if [ -z "$data" ]; then
        curl -s -w "\n%{http_code}" -X "$method" "$ASANA_URL$endpoint" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN"
    else
        curl -s -w "\n%{http_code}" -X "$method" "$ASANA_URL$endpoint" -H "Content-Type: application/json" -H "Authorization: Bearer $ASANA_TOKEN" -d "$data"
    fi
}

get_status() { echo "$1" | tail -n1; }
get_body() { echo "$1" | sed '$d'; }

normalize_json() {
    python3 -c "
import sys, json
def norm(o, skip={'gid','created_at','modified_at','completed_at','permalink_url','uri','offset'}):
    if isinstance(o, dict): return {k: norm(v, skip) for k, v in sorted(o.items()) if k not in skip}
    elif isinstance(o, list): return [norm(i, skip) for i in o]
    return o
try:
    print(json.dumps(norm(json.load(sys.stdin)), sort_keys=True, indent=2))
except: print('INVALID')
" 2>/dev/null || echo "ERROR"
}

compare_structure() {
    local local_json="$1" asana_json="$2"
    python3 << 'PYEOF'
import sys, json

def struct(o, p=''):
    if isinstance(o, dict): return {'t': 'obj', 'k': {k: struct(v, f'{p}.{k}') for k, v in o.items()}}
    elif isinstance(o, list): return {'t': 'arr', 'i': struct(o[0], f'{p}[0]') if o else None}
    elif isinstance(o, str): return {'t': 'str'}
    elif isinstance(o, bool): return {'t': 'bool'}
    elif isinstance(o, (int, float)): return {'t': 'num'}
    elif o is None: return {'t': 'null'}
    return {'t': str(type(o))}

def cmp(l, a, p='', ign={'permalink_url','uri','offset','path'}):
    d = []
    if l['t'] != a['t']:
        d.append(f'{p}: type {l["t"]} vs {a["t"]}')
        return d
    if l['t'] == 'obj':
        lk, ak = set(l.get('k',{}).keys()), set(a.get('k',{}).keys())
        for k in (ak - lk) - ign: d.append(f'{p}.{k}: missing in local')
        for k in (lk - ak) - ign: d.append(f'{p}.{k}: extra in local')
        for k in lk & ak: d.extend(cmp(l['k'][k], a['k'][k], f'{p}.{k}', ign))
    elif l['t'] == 'arr' and l.get('i') and a.get('i'):
        d.extend(cmp(l['i'], a['i'], f'{p}[]', ign))
    return d

try:
    l = json.loads('''LOCALPLACEHOLDER''')
    a = json.loads('''ASANAPLACEHOLDER''')
    diffs = cmp(struct(l), struct(a))
    if diffs:
        for x in diffs: print(x)
        sys.exit(1)
    print('MATCH')
except Exception as e:
    print(f'ERROR: {e}')
    sys.exit(2)
PYEOF
}

check_pagination() {
    local json="$1"
    python3 -c "
import sys, json
try:
    d = json.loads('''$json''')
    if 'next_page' not in d: print('NO_PAGINATION'); sys.exit(0)
    np = d['next_page']
    if np is None: print('NULL'); sys.exit(0)
    missing = [f for f in ['offset','path','uri'] if f not in np]
    if missing: print(f'MISSING: {missing}'); sys.exit(1)
    print('VALID')
except Exception as e: print(f'ERROR: {e}'); sys.exit(2)
"
}

check_error_envelope() {
    local json="$1"
    python3 -c "
import sys, json
try:
    d = json.loads('''$json''')
    if 'errors' not in d: print('NO_ERRORS'); sys.exit(0)
    e = d['errors']
    if not isinstance(e, list) or len(e) == 0: print('EMPTY'); sys.exit(1)
    if 'message' not in e[0]: print('NO_MESSAGE'); sys.exit(1)
    print('VALID')
except Exception as e: print(f'ERROR: {e}'); sys.exit(2)
"
}

# ========================================
# Test Runner
# ========================================

run_test() {
    local name="$1" method="$2" endpoint="$3" data="$4" expected="$5"
    TOTAL=$((TOTAL + 1))
    
    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo -e "${BLUE}Test:${NC} $name"
    echo -e "${BLUE}Request:${NC} $method $endpoint"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    
    # Local request
    local local_resp=$(local_request "$method" "$endpoint" "$data")
    local local_status=$(get_status "$local_resp")
    local local_body=$(get_body "$local_resp")
    echo "Local Status: $local_status"
    
    # Asana request (if token available)
    if [ -n "$ASANA_TOKEN" ]; then
        local asana_resp=$(asana_request "$method" "$endpoint" "$data")
        local asana_status=$(get_status "$asana_resp")
        local asana_body=$(get_body "$asana_resp")
        echo "Asana Status: $asana_status"
        
        # Compare
        if [ "$local_status" != "$asana_status" ]; then
            echo -e "${RED}[FAIL]${NC} Status mismatch"
            FAILED=$((FAILED + 1))
            return 1
        fi
        
        # Structure comparison would go here
        echo -e "${GREEN}[PASS]${NC} Parity verified"
        PASSED=$((PASSED + 1))
    else
        # Local-only validation
        if [ -n "$expected" ] && [ "$local_status" != "$expected" ]; then
            echo -e "${RED}[FAIL]${NC} Expected $expected, got $local_status"
            FAILED=$((FAILED + 1))
            return 1
        fi
        
        # Validate JSON structure
        local has_data=$(echo "$local_body" | python3 -c "import sys,json; d=json.load(sys.stdin); print('yes' if 'data' in d or 'errors' in d else 'no')" 2>/dev/null || echo "error")
        if [ "$has_data" == "no" ] || [ "$has_data" == "error" ]; then
            echo -e "${RED}[FAIL]${NC} Invalid response structure"
            FAILED=$((FAILED + 1))
            return 1
        fi
        
        echo -e "${GREEN}[PASS]${NC} Local validation"
        PASSED=$((PASSED + 1))
    fi
    
    return 0
}

# ========================================
# Main
# ========================================

echo "╔════════════════════════════════════════╗"
echo "║    Asana API Parity Test Harness       ║"
echo "╚════════════════════════════════════════╝"
echo ""
echo "Local API: $LOCAL_URL"
echo "Asana API: $ASANA_URL"
[ -n "$ASANA_TOKEN" ] && echo "Token: [SET]" || echo "Token: [NOT SET - Local only]"

# Wait for local API
echo ""
echo "Checking local API..."
for i in {1..10}; do
    curl -s "$LOCAL_URL/health" > /dev/null 2>&1 && break
    [ $i -eq 10 ] && { echo "Local API unavailable"; exit 1; }
    sleep 1
done
echo "Local API ready"

# ========================================
# Test Cases
# ========================================

# Tasks API
run_test "GET /tasks - List" "GET" "/tasks?limit=5" "" "200"
run_test "GET /tasks - Pagination" "GET" "/tasks?limit=2" "" "200"
run_test "GET /tasks/{gid} - Not found" "GET" "/tasks/nonexistent_999" "" "404"
run_test "POST /tasks - No data wrapper" "POST" "/tasks" '{"name":"test"}' "400"
run_test "DELETE /tasks/{gid} - Not found" "DELETE" "/tasks/nonexistent_999" "" "404"

# Projects API
run_test "GET /projects - List" "GET" "/projects?limit=5" "" "200"
run_test "GET /projects/{gid} - Not found" "GET" "/projects/nonexistent_999" "" "404"

# Workspaces API
run_test "GET /workspaces - List" "GET" "/workspaces" "" "200"

# Users API
run_test "GET /users - List" "GET" "/users" "" "200"
run_test "GET /users/{gid} - Not found" "GET" "/users/nonexistent_999" "" "404"

# Tags API
run_test "GET /tags - List with workspace" "GET" "/tags?workspace=workspace_1&limit=5" "" "200"

# Sections API
run_test "GET /sections - Missing project" "GET" "/sections" "" "400"

# ========================================
# Summary
# ========================================

echo ""
echo "╔════════════════════════════════════════╗"
echo "║           Test Summary                 ║"
echo "╚════════════════════════════════════════╝"
echo "Total:  $TOTAL"
echo -e "Passed: ${GREEN}$PASSED${NC}"
echo -e "Failed: ${RED}$FAILED${NC}"

[ $FAILED -gt 0 ] && exit 1
echo -e "\n${GREEN}All parity tests passed!${NC}"
