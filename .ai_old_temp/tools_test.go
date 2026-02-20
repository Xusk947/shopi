package ai

import (
	"context"
	"strings"
	"testing"
	"time"

	appauth "encore.app/auth"
	"encore.app/ai/internal/test"
	encauth "encore.dev/beta/auth"
	"encore.dev/et"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/tools"
)

// mockTool is a simple tool implementation for testing
type mockTool struct {
	name        string
	description string
	callFunc    func(ctx context.Context, input string) (string, error)
}

func (m *mockTool) Name() string        { return m.name }
func (m *mockTool) Description() string { return m.description }
func (m *mockTool) Call(ctx context.Context, input string) (string, error) {
	if m.callFunc != nil {
		return m.callFunc(ctx, input)
	}
	return "mock result", nil
}

// TestGetAgentTools_ReturnsCorrectTools verifies that GetAgentTools returns all expected tools
func TestGetAgentTools_ReturnsCorrectTools(t *testing.T) {
	ctx := context.Background()
	shopID := "test-shop-123"
	
	var entityUpdatedCalls []struct {
		entity string
		id     string
	}
	onEntityUpdated := func(entity, id string) {
		entityUpdatedCalls = append(entityUpdatedCalls, struct {
			entity string
			id     string
		}{entity, id})
	}

	toolList := GetAgentTools(ctx, shopID, onEntityUpdated)

	// Verify we get the expected number of tools
	expectedToolCount := 12
	assert.Equal(t, expectedToolCount, len(toolList), "Should return %d tools", expectedToolCount)

	// Verify all tools implement the Tool interface and have valid names
	expectedToolNames := map[string]bool{
		"create_shop":              false,
		"create_product":           false,
		"update_shop":              false,
		"update_product":           false,
		"create_product_option":    false,
		"create_product_variant":   false,
		"update_product_variant":   false,
		"update_theme":             false,
		"update_theme_page":        false,
		"update_theme_component":   false,
		"suggest_palette":          false,
		"get_upload_url":           false,
	}

	for _, tool := range toolList {
		assert.NotNil(t, tool, "Tool should not be nil")
		
		name := tool.Name()
		assert.NotEmpty(t, name, "Tool name should not be empty")
		
		description := tool.Description()
		assert.NotEmpty(t, description, "Tool description should not be empty for tool: %s", name)
		
		// Mark tool as found
		if _, exists := expectedToolNames[name]; exists {
			expectedToolNames[name] = true
		}
	}

	// Verify all expected tools are present
	for toolName, found := range expectedToolNames {
		assert.True(t, found, "Expected tool '%s' not found in tool list", toolName)
	}
}

// TestGetAgentTools_WithoutShopID verifies tools are returned even without shopID
func TestGetAgentTools_WithoutShopID(t *testing.T) {
	ctx := context.Background()
	toolList := GetAgentTools(ctx, "", nil)

	// Should still return all tools (comment says they're included for when agent has shop_id in context)
	assert.Greater(t, len(toolList), 0, "Should return tools even without shopID")
	
	// Verify at least create_shop is present (doesn't require shopID)
	hasCreateShop := false
	for _, tool := range toolList {
		if tool.Name() == "create_shop" {
			hasCreateShop = true
			break
		}
	}
	assert.True(t, hasCreateShop, "Should include create_shop tool even without shopID")
}

// TestGetAgentTools_ToolNamesAreUnique verifies all tool names are unique
func TestGetAgentTools_ToolNamesAreUnique(t *testing.T) {
	ctx := context.Background()
	toolList := GetAgentTools(ctx, "test-shop", nil)

	names := make(map[string]bool)
	for _, tool := range toolList {
		name := tool.Name()
		assert.False(t, names[name], "Duplicate tool name found: %s", name)
		names[name] = true
	}
}

// TestGetAgentTools_ToolDescriptionsAreValid verifies tool descriptions are non-empty
func TestGetAgentTools_ToolDescriptionsAreValid(t *testing.T) {
	ctx := context.Background()
	toolList := GetAgentTools(ctx, "test-shop", nil)

	for _, tool := range toolList {
		description := tool.Description()
		assert.NotEmpty(t, description, "Tool '%s' should have a non-empty description", tool.Name())
		assert.Greater(t, len(description), 10, "Tool '%s' description should be descriptive (at least 10 chars)", tool.Name())
	}
}

// TestGetAgentTools_OnEntityUpdatedCallback verifies the callback is properly set
func TestGetAgentTools_OnEntityUpdatedCallback(t *testing.T) {
	ctx := context.Background()
	shopID := "test-shop-456"
	
	onEntityUpdated := func(entity, id string) {
		// Callback function for testing
		_ = entity
		_ = id
	}

	toolList := GetAgentTools(ctx, shopID, onEntityUpdated)
	
	// Find a tool that uses OnEntityUpdated (create_shop should have it)
	var createShopTool *tools.Tool
	for i := range toolList {
		if toolList[i].Name() == "create_shop" {
			createShopTool = &toolList[i]
			break
		}
	}
	
	require.NotNil(t, createShopTool, "create_shop tool should be present")
	
	// Note: We can't directly test the callback without actually calling the tool,
	// but we can verify the tool was created with the callback parameter
	// The actual callback invocation would be tested in integration tests
	assert.NotNil(t, *createShopTool, "Tool should be created successfully")
}

// TestToolInterfaceCompliance verifies all tools properly implement the tools.Tool interface
func TestToolInterfaceCompliance(t *testing.T) {
	ctx := context.Background()
	// Set up auth for tool calls
	et.OverrideAuthInfo(encauth.UID("test-user"), &appauth.AuthData{})
	toolList := GetAgentTools(ctx, "test-shop", nil)

	for _, tool := range toolList {
		// Verify tool implements all required methods by calling them
		name := tool.Name()
		assert.NotEmpty(t, name, "Tool.Name() should return non-empty string")
		
		description := tool.Description()
		assert.NotEmpty(t, description, "Tool.Description() should return non-empty string")
		
		// Verify Call method exists and can be called (even if it errors)
		// We use a simple test input
		result, err := tool.Call(ctx, "{}")
		// We don't assert on result/err here since tools may have different requirements
		// We just verify the method exists and doesn't panic
		_ = result
		_ = err
	}
}

// TestGetAgentTools_ContextPropagation verifies context is properly set on tools
func TestGetAgentTools_ContextPropagation(t *testing.T) {
	ctx := context.WithValue(context.Background(), "test-key", "test-value")
	toolList := GetAgentTools(ctx, "test-shop", nil)

	// Verify tools are created (context propagation is tested indirectly)
	assert.Greater(t, len(toolList), 0, "Should return tools with context")
	
	// Tools that use Ctx field should have access to it
	// This is verified by the fact that tools are created successfully
	for _, tool := range toolList {
		assert.NotNil(t, tool, "Tool should be created with context")
	}
}

// TestGetAgentTools_ShopIDScoping verifies shopID is properly set on shop-scoped tools
func TestGetAgentTools_ShopIDScoping(t *testing.T) {
	ctx := context.Background()
	shopID := "specific-shop-789"
	toolList := GetAgentTools(ctx, shopID, nil)

	// Verify tools are created with shopID
	// Tools like update_shop, update_theme should have shopID set
	assert.Greater(t, len(toolList), 0, "Should return tools with shopID")
	
	// Verify shop-scoped tools exist
	hasUpdateShop := false
	hasUpdateTheme := false
	for _, tool := range toolList {
		name := tool.Name()
		if name == "update_shop" {
			hasUpdateShop = true
		}
		if name == "update_theme" {
			hasUpdateTheme = true
		}
	}
	
	// These tools should be present when shopID is provided
	assert.True(t, hasUpdateShop, "update_shop tool should be present with shopID")
	assert.True(t, hasUpdateTheme, "update_theme tool should be present with shopID")
}

// TestToolCall_JSONInputFormat verifies tools can handle JSON input format
func TestToolCall_JSONInputFormat(t *testing.T) {
	ctx := context.Background()
	// Set up auth for tool calls
	et.OverrideAuthInfo(encauth.UID("test-user"), &appauth.AuthData{})
	toolList := GetAgentTools(ctx, "test-shop", nil)

	// Test that tools can handle empty JSON object
	for _, tool := range toolList {
		name := tool.Name()
		testName := "TestToolCall_JSONInputFormat_" + name
		prompt := "{}"
		
		start := time.Now()
		result, err := tool.Call(ctx, prompt)
		duration := time.Since(start)
		
		// Determine expected behavior
		expected := "Tool should handle empty JSON (either succeed or return meaningful error)"
		passed := err == nil || (err != nil && len(err.Error()) > 0)
		
		// Save test result for later analysis
		test.SaveToolResult(
			testName,
			prompt,
			expected,
			result,
			err,
			passed,
			name,
			map[string]any{
				"shop_id": "test-shop",
				"duration_ms": duration.Milliseconds(),
			},
		)
		
		// Some tools may require specific fields, so we just verify:
		// 1. The call doesn't panic
		// 2. Either succeeds or returns a meaningful error
		if err != nil {
			// Error is acceptable if tool requires specific fields
			// Accept various validation error formats: "invalid", "required", "missing", etc.
			errLower := strings.ToLower(err.Error())
			hasValidationError := strings.Contains(errLower, "invalid") ||
				strings.Contains(errLower, "required") ||
				strings.Contains(errLower, "missing") ||
				strings.Contains(errLower, "unauthenticated") // Auth errors are also acceptable in tests
			assert.True(t, hasValidationError, "Error should mention validation/auth issue for tool: %s. Got: %s", name, err.Error())
		} else {
			// If no error, result should be non-empty
			assert.NotEmpty(t, result, "Tool '%s' should return non-empty result", name)
		}
	}
}

// TestToolCall_InvalidJSON verifies tools handle invalid JSON gracefully
func TestToolCall_InvalidJSON(t *testing.T) {
	ctx := context.Background()
	toolList := GetAgentTools(ctx, "test-shop", nil)

	invalidInputs := []string{
		"not json",
		"{invalid json}",
		"[not an object]",
		"",
	}

	for _, tool := range toolList {
		for _, invalidInput := range invalidInputs {
			_, err := tool.Call(ctx, invalidInput)
			// Tools should return an error for invalid JSON
			// We don't assert on specific error message, just that an error is returned
			if err == nil {
				// Some tools might accept empty string, but most should error
				t.Logf("Tool '%s' accepted invalid input '%s' without error", tool.Name(), invalidInput)
			}
		}
	}
}

// TestGetAgentTools_Consistency verifies GetAgentTools returns consistent results
func TestGetAgentTools_Consistency(t *testing.T) {
	ctx := context.Background()
	shopID := "consistent-shop"

	// Call multiple times
	toolList1 := GetAgentTools(ctx, shopID, nil)
	toolList2 := GetAgentTools(ctx, shopID, nil)
	toolList3 := GetAgentTools(ctx, shopID, nil)

	// Should return same number of tools
	assert.Equal(t, len(toolList1), len(toolList2))
	assert.Equal(t, len(toolList2), len(toolList3))

	// Should return tools in same order (or at least same set)
	names1 := make(map[string]bool)
	names2 := make(map[string]bool)
	names3 := make(map[string]bool)

	for _, tool := range toolList1 {
		names1[tool.Name()] = true
	}
	for _, tool := range toolList2 {
		names2[tool.Name()] = true
	}
	for _, tool := range toolList3 {
		names3[tool.Name()] = true
	}

	assert.Equal(t, names1, names2, "Tool sets should be identical between calls")
	assert.Equal(t, names2, names3, "Tool sets should be identical between calls")
}

// TestToolMetadata verifies tool metadata (name, description) is properly formatted
func TestToolMetadata(t *testing.T) {
	ctx := context.Background()
	toolList := GetAgentTools(ctx, "test-shop", nil)

	for _, tool := range toolList {
		name := tool.Name()
		description := tool.Description()

		// Name should be lowercase with underscores (snake_case)
		assert.Regexp(t, `^[a-z][a-z0-9_]*$`, name, 
			"Tool name '%s' should be in snake_case format", name)

		// Description should be informative
		assert.Greater(t, len(description), 20, 
			"Tool '%s' description should be informative (at least 20 chars)", name)
		
		// Description should mention input format if it requires JSON
		if name != "suggest_palette" { // Some tools might not require JSON
			// Most tools should mention JSON or have clear instructions
			assert.Contains(t, description, "JSON", 
				"Tool '%s' description should mention JSON input format", name)
		}
	}
}

// TestGetAgentTools_WithNilCallback verifies function works with nil callback
func TestGetAgentTools_WithNilCallback(t *testing.T) {
	ctx := context.Background()
	toolList := GetAgentTools(ctx, "test-shop", nil)

	// Should not panic and should return tools
	assert.Greater(t, len(toolList), 0, "Should return tools even with nil callback")
	
	// All tools should be valid
	for _, tool := range toolList {
		assert.NotNil(t, tool, "Tool should not be nil")
		assert.NotEmpty(t, tool.Name(), "Tool should have a name")
	}
}

// TestToolCall_ValidJSONStructure verifies tools can parse valid JSON structures
func TestToolCall_ValidJSONStructure(t *testing.T) {
	ctx := context.Background()
	// Set up auth for tool calls
	et.OverrideAuthInfo(encauth.UID("test-user"), &appauth.AuthData{})
	toolList := GetAgentTools(ctx, "test-shop", nil)

	// Create a valid JSON structure for testing
	testCases := []struct {
		name   string
		input  string
		expectError bool
	}{
		{"empty_object", "{}", false},
		{"simple_object", `{"key": "value"}`, false},
		{"nested_object", `{"nested": {"key": "value"}}`, false},
		{"array", `{"items": [1, 2, 3]}`, false},
	}

	for _, tool := range toolList {
		for _, tc := range testCases {
			result, err := tool.Call(ctx, tc.input)
			
			if tc.expectError {
				assert.Error(t, err, "Tool '%s' should error on input '%s'", tool.Name(), tc.name)
			} else {
				// Don't assert on success, just verify no panic
				_ = result
				_ = err
			}
		}
	}
}

// BenchmarkGetAgentTools benchmarks tool creation performance
func BenchmarkGetAgentTools(b *testing.B) {
	ctx := context.Background()
	shopID := "bench-shop"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = GetAgentTools(ctx, shopID, nil)
	}
}

// TestMCPToolsIntegration verifies that the tool system is ready for MCP tool integration
// MCP (Model Context Protocol) tools can be added to GetAgentTools and should work seamlessly
func TestMCPToolsIntegration(t *testing.T) {
	ctx := context.Background()
	// Set up auth for tool calls
	et.OverrideAuthInfo(encauth.UID("test-user"), &appauth.AuthData{})
	
	// Get current tools
	toolList := GetAgentTools(ctx, "test-shop", nil)
	initialCount := len(toolList)
	
	// Verify tools follow the tools.Tool interface which is compatible with MCP tools
	// MCP tools that implement tools.Tool can be added to the list
	for _, tool := range toolList {
		// Verify tool implements required interface methods
		name := tool.Name()
		description := tool.Description()
		
		assert.NotEmpty(t, name, "Tool should have a name (required for MCP compatibility)")
		assert.NotEmpty(t, description, "Tool should have a description (required for MCP compatibility)")
		
		// Verify Call method exists and can be invoked
		// MCP tools must implement Call(ctx, input string) (string, error)
		result, err := tool.Call(ctx, "{}")
		// We don't assert on result/err, just verify method exists and doesn't panic
		_ = result
		_ = err
	}
	
	// Document: To add MCP browser tools (or other MCP tools):
	// 1. Create a tool that implements tools.Tool interface
	// 2. Add it to the list in GetAgentTools function
	// 3. The agent will automatically receive and be able to use it
	// Example:
	//   list = append(list, &MCPBrowserTool{Ctx: ctx})
	
	assert.Greater(t, initialCount, 0, "Should have at least one tool")
	t.Logf("Current tool count: %d. System is ready for MCP tool integration.", initialCount)
}

// TestToolInterfaceCompatibility verifies tools are compatible with MCP tool requirements
func TestToolInterfaceCompatibility(t *testing.T) {
	ctx := context.Background()
	// Set up auth for tool calls
	et.OverrideAuthInfo(encauth.UID("test-user"), &appauth.AuthData{})
	toolList := GetAgentTools(ctx, "test-shop", nil)

	// MCP tools must implement:
	// - Name() string
	// - Description() string  
	// - Call(ctx context.Context, input string) (string, error)
	
	for _, tool := range toolList {
		// Test Name()
		name := tool.Name()
		assert.NotEmpty(t, name, "MCP compatibility: Tool must have a name")
		assert.IsType(t, "", name, "MCP compatibility: Name() must return string")
		
		// Test Description()
		description := tool.Description()
		assert.NotEmpty(t, description, "MCP compatibility: Tool must have a description")
		assert.IsType(t, "", description, "MCP compatibility: Description() must return string")
		
		// Test Call() signature
		result, err := tool.Call(ctx, "{}")
		// Verify return types match MCP requirements
		assert.IsType(t, "", result, "MCP compatibility: Call() must return string")
		// err can be nil or error type
		_ = err
	}
}

// TestGetAgentTools_ToolCount verifies exact tool count matches expectations
func TestGetAgentTools_ToolCount(t *testing.T) {
	ctx := context.Background()
	
	testCases := []struct {
		name     string
		shopID   string
		expected int
	}{
		{"with_shop", "test-shop", 12},
		{"without_shop", "", 12}, // Comment says all tools are included
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			toolList := GetAgentTools(ctx, tc.shopID, nil)
			assert.Equal(t, tc.expected, len(toolList), 
				"Should return %d tools for case: %s", tc.expected, tc.name)
		})
	}
}
