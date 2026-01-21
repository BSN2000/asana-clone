# Asana API Parity Test Harness

Standalone tool to compare your local Asana replica API with the official Asana API.

## Structure

```
tools/parity-harness/
├── main.go           # Go-based harness (full comparison)
├── run.sh            # Shell-based quick tests
├── test_cases.json   # Test case definitions
└── README.md
```

## Usage

### Shell Script (Quick Tests)

```bash
# Local-only validation
./run.sh

# With Asana comparison
ASANA_TOKEN=your_token ./run.sh
```

### Go Harness (Full Comparison)

```bash
# Build
go build -o parity-test main.go

# Run local-only
./parity-test --local-only

# Run with Asana comparison
./parity-test --token=your_token

# Custom test file
./parity-test --tests=test_cases.json

# JSON output
./parity-test --json

# Verbose
./parity-test --verbose
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `LOCAL_API_URL` | Local API base URL | `http://localhost:8080` |
| `ASANA_API_URL` | Asana API base URL | `https://app.asana.com/api/1.0` |
| `ASANA_TOKEN` | Asana Personal Access Token | (none) |

## Test Case Format

```json
{
  "name": "Test name",
  "method": "GET",
  "path": "/tasks",
  "query_params": {"limit": "5"},
  "request_body": {"data": {}},
  "expected_status": 200,
  "skip_local": false,
  "skip_asana": false
}
```

## What It Checks

1. **Status Code Parity** - Same HTTP status codes
2. **Response Structure** - Matching JSON keys and types
3. **Pagination Format** - `next_page` with `offset`, `path`, `uri`
4. **Error Envelope** - `errors` array with `message` field
5. **Data Wrapper** - Responses wrapped in `{"data": ...}`

## Flags

| Flag | Description |
|------|-------------|
| `--local` | Local API URL |
| `--asana` | Asana API URL |
| `--token` | Asana access token |
| `--timeout` | Request timeout |
| `--verbose` | Show all details |
| `--local-only` | Skip Asana comparison |
| `--tests` | Custom test cases file |
| `--json` | Output as JSON |
| `--ignore-gids` | Ignore GID differences (default: true) |
| `--ignore-times` | Ignore timestamp differences (default: true) |

## Note

This folder is independent from the main codebase. Changes here won't affect your API implementation.
