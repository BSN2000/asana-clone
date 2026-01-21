// Parity Test Harness - Compares local Asana replica with official Asana API
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"sort"
	"strings"
	"time"
)

// ========================================
// Configuration
// ========================================

type Config struct {
	LocalBaseURL string
	AsanaBaseURL string
	AsanaToken   string
	Timeout      time.Duration
	IgnoreFields []string
	IgnoreGIDs   bool
	IgnoreTiming bool
	Verbose      bool
}

// ========================================
// Test Case Definition
// ========================================

type TestCase struct {
	Name           string                 `json:"name"`
	Method         string                 `json:"method"`
	Path           string                 `json:"path"`
	QueryParams    map[string]string      `json:"query_params,omitempty"`
	RequestBody    map[string]interface{} `json:"request_body,omitempty"`
	ExpectedStatus int                    `json:"expected_status,omitempty"`
	SkipLocal      bool                   `json:"skip_local,omitempty"`
	SkipAsana      bool                   `json:"skip_asana,omitempty"`
}

// ========================================
// Response Types
// ========================================

type Response struct {
	StatusCode int
	Body       map[string]interface{}
	RawBody    string
	Error      error
}

type ParityResult struct {
	TestName        string
	LocalResponse   *Response
	AsanaResponse   *Response
	StatusMatch     bool
	StructureMatch  bool
	PaginationMatch bool
	ErrorMatch      bool
	Differences     []string
}

// ========================================
// Harness
// ========================================

type Harness struct {
	config     Config
	httpClient *http.Client
	results    []ParityResult
}

func NewHarness(config Config) *Harness {
	return &Harness{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		results: make([]ParityResult, 0),
	}
}

func (h *Harness) RunTest(tc TestCase) ParityResult {
	result := ParityResult{
		TestName:        tc.Name,
		StatusMatch:     true,
		StructureMatch:  true,
		PaginationMatch: true,
		ErrorMatch:      true,
	}

	// Execute against local API
	if !tc.SkipLocal {
		result.LocalResponse = h.executeRequest(h.config.LocalBaseURL, "", tc)
	}

	// Execute against Asana API
	if !tc.SkipAsana && h.config.AsanaToken != "" {
		result.AsanaResponse = h.executeRequest(h.config.AsanaBaseURL, h.config.AsanaToken, tc)
	}

	// Compare results if both responses exist
	if result.LocalResponse != nil && result.AsanaResponse != nil {
		h.compareResponses(&result)
	}

	h.results = append(h.results, result)
	return result
}

func (h *Harness) executeRequest(baseURL, token string, tc TestCase) *Response {
	resp := &Response{}

	// Build URL
	url := baseURL + tc.Path
	if len(tc.QueryParams) > 0 {
		params := make([]string, 0)
		for k, v := range tc.QueryParams {
			params = append(params, fmt.Sprintf("%s=%s", k, v))
		}
		url += "?" + strings.Join(params, "&")
	}

	// Build request body
	var bodyReader io.Reader
	if tc.RequestBody != nil {
		bodyBytes, err := json.Marshal(tc.RequestBody)
		if err != nil {
			resp.Error = fmt.Errorf("marshal error: %w", err)
			return resp
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	// Create request
	req, err := http.NewRequest(tc.Method, url, bodyReader)
	if err != nil {
		resp.Error = fmt.Errorf("request error: %w", err)
		return resp
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// Execute
	httpResp, err := h.httpClient.Do(req)
	if err != nil {
		resp.Error = fmt.Errorf("http error: %w", err)
		return resp
	}
	defer httpResp.Body.Close()

	resp.StatusCode = httpResp.StatusCode

	// Read body
	bodyBytes, err := io.ReadAll(httpResp.Body)
	if err != nil {
		resp.Error = fmt.Errorf("read error: %w", err)
		return resp
	}
	resp.RawBody = string(bodyBytes)

	// Parse JSON
	if len(bodyBytes) > 0 {
		json.Unmarshal(bodyBytes, &resp.Body)
	}

	return resp
}

func (h *Harness) compareResponses(result *ParityResult) {
	local := result.LocalResponse
	asana := result.AsanaResponse

	// Compare status codes
	if local.StatusCode != asana.StatusCode {
		result.StatusMatch = false
		result.Differences = append(result.Differences,
			fmt.Sprintf("Status: local=%d, asana=%d", local.StatusCode, asana.StatusCode))
	}

	// Compare structure
	if local.Body != nil && asana.Body != nil {
		result.StructureMatch = h.compareStructure(local.Body, asana.Body, "", &result.Differences)
		result.PaginationMatch = h.comparePagination(local.Body, asana.Body, &result.Differences)
		result.ErrorMatch = h.compareErrorEnvelope(local.Body, asana.Body, &result.Differences)
	}
}

func (h *Harness) compareStructure(local, asana interface{}, path string, diffs *[]string) bool {
	// Check ignored fields
	for _, ignore := range h.config.IgnoreFields {
		if strings.HasSuffix(path, ignore) {
			return true
		}
	}

	if local == nil && asana == nil {
		return true
	}
	if local == nil || asana == nil {
		*diffs = append(*diffs, fmt.Sprintf("Nil mismatch at %s", path))
		return false
	}

	localType := reflect.TypeOf(local)
	asanaType := reflect.TypeOf(asana)

	if localType != asanaType {
		*diffs = append(*diffs, fmt.Sprintf("Type mismatch at %s: local=%T, asana=%T", path, local, asana))
		return false
	}

	match := true

	switch localVal := local.(type) {
	case map[string]interface{}:
		asanaVal := asana.(map[string]interface{})

		// Check missing/extra keys
		for key := range asanaVal {
			if _, exists := localVal[key]; !exists && !h.shouldIgnore(key) {
				*diffs = append(*diffs, fmt.Sprintf("Missing in local: %s.%s", path, key))
				match = false
			}
		}
		for key := range localVal {
			if _, exists := asanaVal[key]; !exists && !h.shouldIgnore(key) {
				*diffs = append(*diffs, fmt.Sprintf("Extra in local: %s.%s", path, key))
				match = false
			}
		}

		// Recurse into common keys
		for key, localChild := range localVal {
			if asanaChild, exists := asanaVal[key]; exists {
				childPath := key
				if path != "" {
					childPath = path + "." + key
				}
				if !h.compareStructure(localChild, asanaChild, childPath, diffs) {
					match = false
				}
			}
		}

	case []interface{}:
		asanaVal := asana.([]interface{})
		if len(localVal) != len(asanaVal) {
			*diffs = append(*diffs, fmt.Sprintf("Array length at %s: local=%d, asana=%d", path, len(localVal), len(asanaVal)))
			match = false
		}
		minLen := len(localVal)
		if len(asanaVal) < minLen {
			minLen = len(asanaVal)
		}
		for i := 0; i < minLen; i++ {
			if !h.compareStructure(localVal[i], asanaVal[i], fmt.Sprintf("%s[%d]", path, i), diffs) {
				match = false
			}
		}

	case string:
		asanaVal := asana.(string)
		if h.config.IgnoreGIDs && strings.HasSuffix(path, "gid") {
			return true
		}
		if h.config.IgnoreTiming && isTimestampField(path) {
			return true
		}
		if localVal != asanaVal {
			*diffs = append(*diffs, fmt.Sprintf("Value at %s: local=%q, asana=%q", path, localVal, asanaVal))
			match = false
		}

	case float64:
		if localVal != asana.(float64) {
			*diffs = append(*diffs, fmt.Sprintf("Value at %s: local=%v, asana=%v", path, localVal, asana))
			match = false
		}

	case bool:
		if localVal != asana.(bool) {
			*diffs = append(*diffs, fmt.Sprintf("Value at %s: local=%v, asana=%v", path, localVal, asana))
			match = false
		}
	}

	return match
}

func (h *Harness) shouldIgnore(field string) bool {
	for _, ignore := range h.config.IgnoreFields {
		if field == ignore {
			return true
		}
	}
	return false
}

func isTimestampField(path string) bool {
	fields := []string{"created_at", "modified_at", "completed_at", "due_at", "start_at"}
	for _, f := range fields {
		if strings.HasSuffix(path, f) {
			return true
		}
	}
	return false
}

func (h *Harness) comparePagination(local, asana map[string]interface{}, diffs *[]string) bool {
	localNP, localHas := local["next_page"]
	asanaNP, asanaHas := asana["next_page"]

	if localHas != asanaHas {
		*diffs = append(*diffs, fmt.Sprintf("next_page presence: local=%v, asana=%v", localHas, asanaHas))
		return false
	}

	if !localHas {
		return true
	}

	localMap, localIsMap := localNP.(map[string]interface{})
	asanaMap, asanaIsMap := asanaNP.(map[string]interface{})

	if localIsMap != asanaIsMap {
		*diffs = append(*diffs, "next_page type mismatch")
		return false
	}

	if !localIsMap {
		return true
	}

	required := []string{"offset", "path", "uri"}
	match := true
	for _, field := range required {
		_, localHasField := localMap[field]
		_, asanaHasField := asanaMap[field]
		if localHasField != asanaHasField {
			*diffs = append(*diffs, fmt.Sprintf("next_page.%s: local=%v, asana=%v", field, localHasField, asanaHasField))
			match = false
		}
	}

	return match
}

func (h *Harness) compareErrorEnvelope(local, asana map[string]interface{}, diffs *[]string) bool {
	localErr, localHas := local["errors"]
	asanaErr, asanaHas := asana["errors"]

	if localHas != asanaHas {
		*diffs = append(*diffs, fmt.Sprintf("errors presence: local=%v, asana=%v", localHas, asanaHas))
		return false
	}

	if !localHas {
		return true
	}

	localArr, localIsArr := localErr.([]interface{})
	asanaArr, asanaIsArr := asanaErr.([]interface{})

	if localIsArr != asanaIsArr {
		*diffs = append(*diffs, "errors type mismatch")
		return false
	}

	if !localIsArr || len(localArr) == 0 || len(asanaArr) == 0 {
		return true
	}

	localErrObj, _ := localArr[0].(map[string]interface{})
	asanaErrObj, _ := asanaArr[0].(map[string]interface{})

	_, localHasMsg := localErrObj["message"]
	_, asanaHasMsg := asanaErrObj["message"]

	if localHasMsg != asanaHasMsg {
		*diffs = append(*diffs, "error.message presence mismatch")
		return false
	}

	return true
}

func (h *Harness) GetResults() []ParityResult {
	return h.results
}

func (h *Harness) PrintReport() {
	fmt.Println("========================================")
	fmt.Println("Asana API Parity Test Report")
	fmt.Println("========================================")

	passed, failed := 0, 0

	for _, r := range h.results {
		status := "✓ PASS"
		if !r.StatusMatch || !r.StructureMatch {
			status = "✗ FAIL"
			failed++
		} else {
			passed++
		}

		fmt.Printf("[%s] %s\n", status, r.TestName)

		if h.config.Verbose || status == "✗ FAIL" {
			if r.LocalResponse != nil {
				fmt.Printf("    Local: %d\n", r.LocalResponse.StatusCode)
			}
			if r.AsanaResponse != nil {
				fmt.Printf("    Asana: %d\n", r.AsanaResponse.StatusCode)
			}
			for _, diff := range r.Differences {
				fmt.Printf("    - %s\n", diff)
			}
		}
	}

	fmt.Println()
	fmt.Printf("Total: %d | Passed: %d | Failed: %d\n", len(h.results), passed, failed)
	fmt.Println("========================================")
}

// ========================================
// Default Test Cases
// ========================================

func getDefaultTestCases() []TestCase {
	return []TestCase{
		// Tasks API
		{Name: "GET /tasks - List", Method: "GET", Path: "/tasks", QueryParams: map[string]string{"limit": "5"}, ExpectedStatus: 200},
		{Name: "GET /tasks - Pagination", Method: "GET", Path: "/tasks", QueryParams: map[string]string{"limit": "2"}, ExpectedStatus: 200},
		{Name: "GET /tasks/{gid} - Not found", Method: "GET", Path: "/tasks/nonexistent_999", ExpectedStatus: 404},
		{Name: "POST /tasks - No data wrapper", Method: "POST", Path: "/tasks", RequestBody: map[string]interface{}{"name": "test"}, ExpectedStatus: 400},
		{Name: "POST /tasks - Empty data", Method: "POST", Path: "/tasks", RequestBody: map[string]interface{}{"data": map[string]interface{}{}}, ExpectedStatus: 400},
		{Name: "PUT /tasks/{gid} - Not found", Method: "PUT", Path: "/tasks/nonexistent_999", RequestBody: map[string]interface{}{"data": map[string]interface{}{"name": "x"}}, ExpectedStatus: 404},
		{Name: "DELETE /tasks/{gid} - Not found", Method: "DELETE", Path: "/tasks/nonexistent_999", ExpectedStatus: 404},

		// Projects API
		{Name: "GET /projects - List", Method: "GET", Path: "/projects", QueryParams: map[string]string{"limit": "5"}, ExpectedStatus: 200},
		{Name: "GET /projects/{gid} - Not found", Method: "GET", Path: "/projects/nonexistent_999", ExpectedStatus: 404},

		// Workspaces API
		{Name: "GET /workspaces - List", Method: "GET", Path: "/workspaces", ExpectedStatus: 200},

		// Users API
		{Name: "GET /users - List", Method: "GET", Path: "/users", ExpectedStatus: 200},
		{Name: "GET /users/{gid} - Not found", Method: "GET", Path: "/users/nonexistent_999", ExpectedStatus: 404},

		// Tags API
		{Name: "GET /tags - Missing workspace", Method: "GET", Path: "/tags", ExpectedStatus: 400},

		// Sections API
		{Name: "GET /sections - Missing project", Method: "GET", Path: "/sections", ExpectedStatus: 400},
	}
}

// ========================================
// Main
// ========================================

var (
	localURL    = flag.String("local", "http://localhost:8080", "Local API URL")
	asanaURL    = flag.String("asana", "https://app.asana.com/api/1.0", "Asana API URL")
	token       = flag.String("token", "", "Asana token (or ASANA_TOKEN env)")
	timeout     = flag.Duration("timeout", 30*time.Second, "Request timeout")
	verbose     = flag.Bool("verbose", false, "Verbose output")
	localOnly   = flag.Bool("local-only", false, "Test local API only")
	testFile    = flag.String("tests", "", "JSON file with test cases")
	outputJSON  = flag.Bool("json", false, "Output as JSON")
	ignoreGIDs  = flag.Bool("ignore-gids", true, "Ignore GID differences")
	ignoreTimes = flag.Bool("ignore-times", true, "Ignore timestamp differences")
)

func main() {
	flag.Parse()

	asanaToken := *token
	if asanaToken == "" {
		asanaToken = os.Getenv("ASANA_TOKEN")
	}

	if asanaToken == "" && !*localOnly {
		fmt.Println("Warning: ASANA_TOKEN not set. Running local-only mode.")
		*localOnly = true
	}

	config := Config{
		LocalBaseURL: *localURL,
		AsanaBaseURL: *asanaURL,
		AsanaToken:   asanaToken,
		Timeout:      *timeout,
		IgnoreFields: []string{"permalink_url"},
		IgnoreGIDs:   *ignoreGIDs,
		IgnoreTiming: *ignoreTimes,
		Verbose:      *verbose,
	}

	harness := NewHarness(config)

	// Load test cases
	var testCases []TestCase
	if *testFile != "" {
		data, err := os.ReadFile(*testFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading test file: %v\n", err)
			os.Exit(1)
		}
		if err := json.Unmarshal(data, &testCases); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing test file: %v\n", err)
			os.Exit(1)
		}
	} else {
		testCases = getDefaultTestCases()
	}

	fmt.Printf("Running %d parity tests against %s\n\n", len(testCases), *localURL)

	// Run tests
	for _, tc := range testCases {
		if *localOnly {
			tc.SkipAsana = true
		}
		harness.RunTest(tc)
	}

	// Output
	if *outputJSON {
		output := struct {
			Results []ParityResult `json:"results"`
			Summary struct {
				Total  int `json:"total"`
				Passed int `json:"passed"`
				Failed int `json:"failed"`
			} `json:"summary"`
		}{Results: harness.GetResults()}

		for _, r := range harness.GetResults() {
			output.Summary.Total++
			if r.StatusMatch && r.StructureMatch {
				output.Summary.Passed++
			} else {
				output.Summary.Failed++
			}
		}

		data, _ := json.MarshalIndent(output, "", "  ")
		fmt.Println(string(data))
	} else {
		harness.PrintReport()
	}

	// Exit code
	for _, r := range harness.GetResults() {
		if !r.StatusMatch || !r.StructureMatch {
			os.Exit(1)
		}
	}
}

// ========================================
// Utility Functions
// ========================================

func NormalizeJSON(data map[string]interface{}, ignoreFields []string) map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range data {
		skip := false
		for _, ignore := range ignoreFields {
			if key == ignore {
				skip = true
				break
			}
		}
		if skip {
			continue
		}

		switch v := value.(type) {
		case map[string]interface{}:
			result[key] = NormalizeJSON(v, ignoreFields)
		case []interface{}:
			normalized := make([]interface{}, len(v))
			for i, item := range v {
				if m, ok := item.(map[string]interface{}); ok {
					normalized[i] = NormalizeJSON(m, ignoreFields)
				} else {
					normalized[i] = item
				}
			}
			result[key] = normalized
		default:
			result[key] = value
		}
	}
	return result
}

func SortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
