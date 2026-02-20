package ai

import (
	"context"
	"testing"
	"time"

	appauth "encore.app/auth"
	"encore.app/ai/internal/test"
	encauth "encore.dev/beta/auth"
	"encore.dev/et"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLLMTestResultSaving demonstrates how to save LLM test results
func TestLLMTestResultSaving(t *testing.T) {
	testName := "TestToolCall_JSONInputFormat"
	prompt := "Test prompt for tool calling"
	expected := "Tool should return success"
	actual := "Tool executed successfully"
	passed := true
	
	err := test.SaveResult(testName, prompt, expected, actual, passed, nil, "gemini", "gemini-2.5-flash", 100*time.Millisecond, map[string]any{
		"tool_name": "create_product",
		"shop_id": "test-shop",
	})
	
	require.NoError(t, err, "Should save test result without error")
	
	// Verify file was created
	files, err := test.ListResults()
	require.NoError(t, err)
	assert.Greater(t, len(files), 0, "Should have at least one test result file")
}

// TestSaveLLMResultExample demonstrates how to save LLM test results in a real test
func TestSaveLLMResultExample(t *testing.T) {
	ctx := context.Background()
	
	// Set up auth for the test
	et.OverrideAuthInfo(encauth.UID("test-user"), &appauth.AuthData{})
	
	// Get tools
	toolList := GetAgentTools(ctx, "test-shop", nil)
	require.Greater(t, len(toolList), 0)
	
	// Test a tool
	tool := toolList[0]
	testName := "Test_" + tool.Name()
	prompt := `{"title": "Test Product"}`
	
	start := time.Now()
	actual, err := tool.Call(ctx, prompt)
	duration := time.Since(start)
	
	// Determine if test passed (example: check if no error or contains expected keywords)
	expected := "success" // What we expect to see
	passed := err == nil && len(actual) > 0
	
	// Save result
	saveErr := test.SaveResult(
		testName,
		prompt,
		expected,
		actual,
		passed,
		err,
		"gemini", // provider
		"gemini-2.5-flash", // model
		duration,
		map[string]any{
			"tool_name": tool.Name(),
			"shop_id": "test-shop",
		},
	)
	
	if saveErr != nil {
		t.Logf("Failed to save test result: %v", saveErr)
	}
	
	if !passed {
		t.Errorf("Test failed: expected '%s', got '%s', error: %v", expected, actual, err)
	}
}
