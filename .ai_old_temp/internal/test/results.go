package test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Result represents a single LLM test case result.
type Result struct {
	TestName  string         `json:"test_name"`
	Timestamp time.Time      `json:"timestamp"`
	Prompt    string         `json:"prompt"`
	Expected  string         `json:"expected,omitempty"`      // What we expected
	Actual    string         `json:"actual"`                  // What LLM actually returned
	Passed    bool           `json:"passed"`                  // Whether test passed
	Error     string         `json:"error,omitempty"`         // Error message if failed
	Provider  string         `json:"provider,omitempty"`      // LLM provider used
	Model     string         `json:"model,omitempty"`         // Model used
	Duration  string         `json:"duration,omitempty"`      // How long it took
	Metadata  map[string]any `json:"metadata,omitempty"`  // Additional context
}

// TestRun represents all test results from a single test execution.
type TestRun struct {
	Started   time.Time `json:"started"`
	Completed time.Time `json:"completed"`
	Results   []Result  `json:"results"`
}

var (
	// currentRun stores all results for the current test run
	currentRun *TestRun
	runMu      sync.RWMutex
	runStarted time.Time
)

// SaveResult saves a test result to the current test run.
// All results from a single test execution are accumulated in one file with timestamp.
// This function is safe to call even if saving fails (e.g., in CI) - it won't break tests.
// The testdata directory is relative to the ai package root.
func SaveResult(testName string, prompt, expected, actual string, passed bool, err error, provider, model string, duration time.Duration, metadata map[string]any) error {
	result := Result{
		TestName:  testName,
		Timestamp: time.Now(),
		Prompt:    prompt,
		Expected:  expected,
		Actual:    actual,
		Passed:    passed,
		Provider:  provider,
		Model:     model,
		Duration:  duration.String(),
		Metadata:  metadata,
	}

	if err != nil {
		result.Error = err.Error()
	}

	// Initialize test run if not exists
	runMu.Lock()
	if currentRun == nil {
		runStarted = time.Now()
		currentRun = &TestRun{
			Started: runStarted,
			Results: []Result{},
		}
	}
	
	// Add result to current run
	currentRun.Results = append(currentRun.Results, result)
	currentRun.Completed = time.Now()
	runMu.Unlock()

	// Save to disk with timestamp
	return saveRunToDisk()
}

// saveRunToDisk saves the current test run to disk with timestamp in filename
func saveRunToDisk() error {
	runMu.RLock()
	run := currentRun
	started := runStarted
	runMu.RUnlock()

	if run == nil || len(run.Results) == 0 {
		return nil // Nothing to save
	}

	// Create directory if it doesn't exist
	dir := filepath.Join("testdata", "llm_results")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create testdata directory: %w", err)
	}

	// Generate filename with timestamp: test_results_YYYYMMDD_HHMMSS.json
	timestamp := started.Format("20060102_150405")
	filename := fmt.Sprintf("test_results_%s.json", timestamp)
	path := filepath.Join(dir, filename)

	// Write JSON file
	data, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal test run: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write test run: %w", err)
	}

	return nil
}

// sanitizeFilename removes unsafe characters from test name for use in filename
func sanitizeFilename(name string) string {
	var result []rune
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			result = append(result, r)
		} else if r == ' ' || r == '/' {
			result = append(result, '_')
		}
	}
	if len(result) == 0 {
		return "test"
	}
	return string(result)
}

// LoadRun loads a test run from file
func LoadRun(filename string) (*TestRun, error) {
	path := filepath.Join("testdata", "llm_results", filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read test run: %w", err)
	}

	var run TestRun
	if err := json.Unmarshal(data, &run); err != nil {
		return nil, fmt.Errorf("failed to unmarshal test run: %w", err)
	}

	return &run, nil
}

// LoadResult loads a single test result from file (for backward compatibility)
// This loads the first result from a test run file
func LoadResult(filename string) (*Result, error) {
	run, err := LoadRun(filename)
	if err != nil {
		return nil, err
	}
	
	if len(run.Results) == 0 {
		return nil, fmt.Errorf("test run has no results")
	}
	
	return &run.Results[0], nil
}

// ListResults returns all test result filenames
func ListResults() ([]string, error) {
	dir := filepath.Join("testdata", "llm_results")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read test results directory: %w", err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			files = append(files, entry.Name())
		}
	}

	return files, nil
}

// ResetRun clears the current test run (useful for testing or starting a new run)
func ResetRun() {
	runMu.Lock()
	currentRun = nil
	runStarted = time.Time{}
	runMu.Unlock()
}
