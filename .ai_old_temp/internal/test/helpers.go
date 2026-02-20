package test

import (
	"context"
	"time"
)

// Tool is a minimal interface for tools (matches tools.Tool)
type Tool interface {
	Name() string
	Call(ctx context.Context, input string) (string, error)
}

// SaveToolResult is a helper function to save tool test results easily.
// It automatically extracts provider/model info and saves the result.
func SaveToolResult(testName, prompt, expected string, actual string, err error, passed bool, toolName string, metadata map[string]any) {
	if metadata == nil {
		metadata = make(map[string]any)
	}
	metadata["tool_name"] = toolName

	// Try to save, but don't fail test if saving fails
	_ = SaveResult(
		testName,
		prompt,
		expected,
		actual,
		passed,
		err,
		"auto", // Provider selected automatically by backend
		"auto", // Model selected automatically by backend
		0,      // Duration not tracked in this helper
		metadata,
	)
}

// RunToolTestAndSave runs a tool test and saves the result automatically.
func RunToolTestAndSave(ctx context.Context, testName string, tool Tool, prompt, expected string, metadata map[string]any) (string, error) {
	start := time.Now()
	actual, err := tool.Call(ctx, prompt)
	duration := time.Since(start)

	passed := err == nil && len(actual) > 0

	if metadata == nil {
		metadata = make(map[string]any)
	}
	metadata["tool_name"] = tool.Name()

	_ = SaveResult(
		testName,
		prompt,
		expected,
		actual,
		passed,
		err,
		"auto",
		"auto",
		duration,
		metadata,
	)

	return actual, err
}
