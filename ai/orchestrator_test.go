package ai

import (
	"context"
	"strings"
	"testing"

	"encore.app/ai/flows"
	appauth "encore.app/auth"
	"encore.app/products"
	"encore.app/shops"
	"encore.dev/beta/auth"
	"encore.dev/et"
	"github.com/stretchr/testify/require"
)

// TestOrchestratorFlow_RealRun is an integration test that runs with a shop context.
// It creates one shop and one product; all subtests reuse the same shop_id so the
// orchestrator and agents operate within a consistent shop/catalog context.
// Requires GEMINI_API_KEY or GOOGLE_API_KEY. Run: encore test ./ai -run TestOrchestratorFlow_RealRun
func TestOrchestratorFlow_RealRun(t *testing.T) {
	apiKey := GeminiAPIKey()
	if apiKey == "" {
		t.Skip("set GEMINI_API_KEY or GOOGLE_API_KEY to run")
	}
	ctx := context.Background()
	flow, err := BuildOrchestratorFlow(ctx, apiKey)
	if err != nil || flow == nil {
		t.Skip("orchestrator flow not built")
	}

	userID := auth.UID("018d46e0-0000-7000-8000-000000000000")
	authData := &appauth.AuthData{}
	et.OverrideAuthInfo(userID, authData)
	// Auth context for nested calls (flow -> tools -> shops/products API).
	ctx = auth.WithContext(ctx, userID, authData)

	// Single shop for the whole test.
	shopResp, err := shops.CreateShop(ctx, &shops.CreateShopParams{Name: "Orchestrator Test Shop"})
	require.NoError(t, err)
	require.NotEmpty(t, shopResp.Shop.ID)
	shopID := shopResp.Shop.ID
	t.Logf("shop_id for test: %s", shopID)

	// Create one product in the shop (agents can "see" the catalog).
	desc := "Test product for orchestrator integration test"
	productResp, err := products.CreateProduct(ctx, &products.CreateProductParams{
		ShopID:      shopID,
		Title:       "Test product",
		Description: &desc,
	})
	require.NoError(t, err)
	require.NotEmpty(t, productResp.Product.ID)
	price := 99.99
	_, err = products.CreateVariant(ctx, productResp.Product.ID, &products.CreateVariantParams{
		ProductID: productResp.Product.ID,
		Title:     "Default",
		Price:     &price,
	})
	require.NoError(t, err)
	t.Logf("created product in shop: %s", productResp.Product.Title)

	runStream := func(t *testing.T, query string) string {
		var response strings.Builder
		streamCh := flow.Stream(ctx, flows.OrchestratorInput{Query: query, ShopID: shopID})
		tasksCompleted := 0
		for result, streamErr := range streamCh {
			if streamErr != nil {
				t.Fatalf("stream error: %v", streamErr)
			}
			if result == nil {
				continue
			}
			if result.Done {
				if result.Output.TasksCompleted > 0 {
					tasksCompleted = result.Output.TasksCompleted
				}
				break
			}
			response.WriteString(result.Stream)
		}
		text := response.String()
		t.Logf("Model response (%d tasks): %s", tasksCompleted, text)
		return text
	}

	t.Run("Design", func(t *testing.T) {
		text := runStream(t, "Set the primary theme color to blue")
		require.NotEmpty(t, text, "expected a non-empty theme response")
	})

	t.Run("Product", func(t *testing.T) {
		text := runStream(t, "What product exists in the catalog? Describe it.")
		require.NotEmpty(t, text, "expected a non-empty catalog response")
	})

	t.Run("Product_add", func(t *testing.T) {
		text := runStream(t, "Add a product to the catalog: White T-shirt, 1500.")
		require.NotEmpty(t, text, "expected a non-empty response when adding a product")
	})

	t.Run("General", func(t *testing.T) {
		text := runStream(t, "How do I add a product to the catalog?")
		require.NotEmpty(t, text, "expected a non-empty response")
	})
}
