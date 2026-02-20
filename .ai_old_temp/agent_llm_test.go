package ai

import (
	"context"
	"strings"
	"testing"
	"time"

	appauth "encore.app/auth"
	"encore.app/ai/internal/llm"
	"encore.app/ai/internal/test"
	encauth "encore.dev/beta/auth"
	"encore.dev/et"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAgentWithLLM_RealResponse tests the agent with real LLM and saves the response
func TestAgentWithLLM_RealResponse(t *testing.T) {
	ctx := context.Background()
	
	// Get LLM (backend selects automatically)
	llm, err := selectAndCreateLLM(ctx)
	if err != nil {
		t.Skipf("Skipping test: no LLM available: %v", err)
		return
	}
	
	// Get provider/model info for saving
	provider, model, _ := getLLMProviderInfo(ctx)
	
	testCases := []struct {
		name        string
		prompt      string
		shopID      string
		expected    string // What we expect (can be partial match)
		description string
	}{
		{
			name:        "SimpleGreeting",
			prompt:      "Привет! Как дела?",
			shopID:      "",
			expected:    "привет", // Partial match - should contain greeting
			description: "Simple greeting test",
		},
		{
			name:        "ShopCreationQuestion",
			prompt:      "Как создать магазин?",
			shopID:      "",
			expected:    "созда", // Should mention creation (accepts "создать", "создан", "создание", etc.)
			description: "Question about shop creation",
		},
		{
			name:        "ProductQuestion",
			prompt:      "Что такое товар?",
			shopID:      "test-shop-123",
			expected:    "товар", // Should mention product
			description: "Question about products",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Set up auth for each test case
			et.OverrideAuthInfo(encauth.UID("test-user"), &appauth.AuthData{})
			start := time.Now()
			
			// Call agent with real LLM
			answer, err := runAgentOnce(
				ctx,
				llm,
				tc.prompt,
				tc.shopID,
				GetAgentTools(ctx, tc.shopID, nil),
				nil, // no image IDs
				"",  // no page context
				nil, // no streaming
				nil, // no callbacks
			)
			
			duration := time.Since(start)
			
			// Determine if test passed
			passed := err == nil && len(answer) > 0
			if tc.expected != "" && passed {
			// Check if answer contains expected keywords (case-insensitive)
			answerLower := strings.ToLower(answer)
			expectedLower := strings.ToLower(tc.expected)
			passed = strings.Contains(answerLower, expectedLower)
			}
			
			// Save real LLM response
			saveErr := test.SaveResult(
				"TestAgentWithLLM_"+tc.name,
				tc.prompt,
				tc.expected,
				answer,
				passed,
				err,
				provider,
				model,
				duration,
				map[string]any{
					"shop_id":     tc.shopID,
					"description": tc.description,
					"test_type":   "agent_llm",
				},
			)
			
			if saveErr != nil {
				t.Logf("Failed to save test result: %v", saveErr)
			}
			
			// Assertions
			require.NoError(t, err, "Agent should not return error")
			assert.NotEmpty(t, answer, "Agent should return a response")
			
			if tc.expected != "" {
				assert.Contains(t, strings.ToLower(answer), strings.ToLower(tc.expected), 
					"Response should contain expected keywords")
			}
			
			t.Logf("LLM Response (%s/%s): %s", provider, model, answer)
		})
	}
}

// TestAgentEndpoint_RealResponse tests the Agent API endpoint with real LLM
func TestAgentEndpoint_RealResponse(t *testing.T) {
	ctx := context.Background()
	
	// Initialize service
	svc, err := initService()
	require.NoError(t, err)
	
	testCases := []struct {
		name     string
		prompt   string
		shopID   string
		expected string
	}{
		{
			name:     "HelloWorld",
			prompt:   "Привет!",
			shopID:   "",
			expected: "привет",
		},
		{
			name:     "HelpRequest",
			prompt:   "Помоги мне",
			shopID:   "",
			expected: "помощь",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Set up auth for each test case
			et.OverrideAuthInfo(encauth.UID("test-user"), &appauth.AuthData{})
			start := time.Now()
			
			// Call Agent endpoint
			resp, err := svc.Agent(ctx, &AgentParams{
				Prompt: tc.prompt,
				ShopID: tc.shopID,
			})
			
			duration := time.Since(start)
			
			// Get provider/model info
			provider, model, _ := getLLMProviderInfo(ctx)
			
			actual := ""
			passed := false
			if err == nil && resp != nil {
				actual = resp.Message
			passed = len(actual) > 0
			if tc.expected != "" {
				passed = strings.Contains(strings.ToLower(actual), strings.ToLower(tc.expected))
			}
			}
			
			// Save result
			_ = test.SaveResult(
				"TestAgentEndpoint_"+tc.name,
				tc.prompt,
				tc.expected,
				actual,
				passed,
				err,
				provider,
				model,
				duration,
				map[string]any{
					"shop_id":   tc.shopID,
					"test_type": "agent_endpoint",
				},
			)
			
			require.NoError(t, err, "Agent endpoint should not return error")
			require.NotNil(t, resp, "Agent should return response")
			assert.True(t, resp.Success, "Agent should return success")
			assert.NotEmpty(t, resp.Message, "Agent should return message")
			
			t.Logf("Agent Response: %s", resp.Message)
		})
	}
}

// getLLMProviderInfo gets the provider and model that would be used
func getLLMProviderInfo(ctx context.Context) (provider, model string, err error) {
	// Try to select provider to see what would be used
	prov, mod, err := llm.SelectProvider(ctx)
	if err != nil {
		return "unknown", "unknown", err
	}
	return prov, mod, nil
}
