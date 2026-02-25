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

// TestOrchestratorFlow_RealRun — единый интеграционный тест с контекстом магазина.
// Создаётся один магазин и один товар в нём; все подтесты идут с одним shop_id,
// чтобы оркестратор и агенты «знали» магазин и каталог.
// Требует GEMINI_API_KEY или GOOGLE_API_KEY. Запуск: encore test ./ai -run TestOrchestratorFlow_RealRun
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
	// Контекст с auth для вложенных вызовов (flow -> tools -> shops/products API).
	ctx = auth.WithContext(ctx, userID, authData)

	// Один магазин для всего теста
	shopResp, err := shops.CreateShop(ctx, &shops.CreateShopParams{Name: "Orchestrator Test Shop"})
	require.NoError(t, err)
	require.NotEmpty(t, shopResp.Shop.ID)
	shopID := shopResp.Shop.ID
	t.Logf("shop_id для теста: %s", shopID)

	// В магазине один товар (агенты «видят» каталог)
	desc := "Тестовый товар для интеграционного теста оркестратора"
	productResp, err := products.CreateProduct(ctx, &products.CreateProductParams{
		ShopID:      shopID,
		Title:       "Тестовый товар",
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
	t.Logf("в магазине создан товар: %s", productResp.Product.Title)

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
		t.Logf("Ответ ИИ (%d задач): %s", tasksCompleted, text)
		return text
	}

	t.Run("Design", func(t *testing.T) {
		text := runStream(t, "Сделай основной цвет темы синим")
		require.NotEmpty(t, text, "ожидался непустой ответ по теме")
	})

	t.Run("Product", func(t *testing.T) {
		text := runStream(t, "Какой товар есть в каталоге? Опиши его.")
		require.NotEmpty(t, text, "ожидался непустой ответ про каталог")
	})

	t.Run("Product_add", func(t *testing.T) {
		text := runStream(t, "Добавь в каталог товар: Футболка белая, 1500 рублей.")
		require.NotEmpty(t, text, "ожидался непустой ответ при добавлении товара")
	})

	t.Run("General", func(t *testing.T) {
		text := runStream(t, "Как мне добавить товар в каталог?")
		require.NotEmpty(t, text, "ожидался непустой ответ")
	})
}
