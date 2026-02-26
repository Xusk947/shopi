package flows

import (
	"context"
	"errors"
	"strings"

	"encore.app/ai/core"
	"encore.app/ai/tools"
	"github.com/firebase/genkit/go/ai"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

const productFlowName = "product-shop"

const promptNameProductShop = "product-shop"

// formatHistoryForPrompt turns chat history into a string for the prompt (so the model sees prior turns).
func formatHistoryForPrompt(history []core.Message) string {
	if len(history) == 0 {
		return "(none)"
	}
	const maxLen = 4000
	var b strings.Builder
	for _, m := range history {
		who := "User"
		if m.Role == "model" || m.Role == "assistant" {
			who = "Assistant"
		}
		text := m.Content
		if len(text) > 800 {
			text = text[:800] + "..."
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(who + ": " + text)
		if b.Len() >= maxLen {
			break
		}
	}
	return b.String()
}

// ErrShopIDRequired возвращается, если флоу продуктов вызван без shop_id.
var ErrShopIDRequired = errors.New("shop_id is required for product flow")

// ProductFlowInput — вход флоу управления товарами. ShopID обязателен (контекст магазина).
type ProductFlowInput struct {
	Query       string            `json:"query"`
	ShopID      string            `json:"shop_id"`
	ImageParts  []ImagePart       `json:"image_parts,omitempty"` // инлайн-части изображений (mime+base64) для LLM
	ImageIDs    []string          `json:"image_ids,omitempty"`   // media ID — подставлять в create_product/update_product image_ids
	History     []core.Message    `json:"history,omitempty"`
	PageContext *core.PageContext `json:"page_context,omitempty"`
}

// ProductFlowOutput — выход флоу (стрим идёт в sendChunk).
type ProductFlowOutput struct{}

// ProductFlow — стриминговый флоу агента каталога (только инструменты продукта + контекст магазина).
type ProductFlow = *gcore.Flow[ProductFlowInput, ProductFlowOutput, string]

const productSystemPromptPrefix = `You are the product catalog agent for a single shop. You create, update, and delete products only in the **current shop**.

## Shop context

- Current shop for this session: **`
const productSystemPromptSuffix = `**. All operations apply only to this shop.
- create_product, update_product, etc. are scoped to this shop via context. For **get_upload_url** always pass shop_id from context.
- Do not use another shop_id. If asked for something outside the current shop, decline politely.

## Creating a product with options and variants (e.g. Nike sneakers green/red)

1. **create_product** — title (required); optional description, tags, product_type, vendor, image_ids. Price is set in variants.
2. **create_product_option** — add option (Color, Size). name (e.g. Color), position (0,1,...), values — array of {value, image_ids}. Response includes option_value_ids — use them in step 3.
3. **create_product_variant** — per option value (or one Default): product_id, title (e.g. Green, Red), price, option_value_ids from step 2, image_ids (one image per variant if available).

Example: "create Nike sneakers in green and red, one photo per color" → create_product(title: "Nike Sneakers") → create_product_option(name: "Color", values: [{value: "Green", image_ids: [id1]}, {value: "Red", image_ids: [id2]}]) → create_product_variant for each option_value_id with price and image_ids.

## Tools

- **create_product** — title (req.), optional description, tags, product_type, vendor, image_ids. No price.
- **update_product** — product_id (req.), optional title, description, tags, vendor, product_type, status, image_ids.
- **delete_product** — product_id (req.).
- **create_product_option** — product_id, name, position, values (each: value, optional image_ids). Returns option_value_ids for create_product_variant.
- **create_product_variant** — product_id, title, optional price, option_value_ids, image_ids.
- **update_product_variant** — variant_id, optional title, price, inventory_quantity.
- **get_upload_url** / **complete_upload** — file upload; use returned media_id in image_ids.

Act on the user request. **Do not ask questions.** Use sensible defaults (price, options) when needed. Respond in the same language as the user.
`

// DefineProductFlow создаёт стриминговый флоу: промпт product-shop + только инструменты продукта.
// productTools должны содержать только инструменты каталога (create/update/delete product, options, variants, get_upload_url, complete_upload).
// ShopID в инпуте обязателен — без него флоу вернёт ErrShopIDRequired.
func DefineProductFlow(g *genkit.Genkit, productTools []ai.ToolRef) ProductFlow {
	return genkit.DefineStreamingFlow(g, productFlowName,
		func(ctx context.Context, input ProductFlowInput, sendChunk gcore.StreamCallback[string]) (ProductFlowOutput, error) {
			if input.ShopID == "" {
				return ProductFlowOutput{}, ErrShopIDRequired
			}
			ctx = tools.WithShopID(ctx, input.ShopID)

			// Page context for the model
			pageCtxStr := ""
			if input.PageContext != nil {
				pageCtxStr = "\n\n**Page context:** " + input.PageContext.Type
				if input.PageContext.Route != "" {
					pageCtxStr += ", route: " + input.PageContext.Route
				}
				if input.PageContext.ProductID != "" {
					pageCtxStr += ", product: " + input.PageContext.ProductID
				}
			}

			// Мультимодальный ввод: пользователь приложил изображения — модель видит картинки и знает media ID для create_product image_ids.
			if len(input.ImageParts) > 0 {
				systemText := productSystemPromptPrefix + input.ShopID + productSystemPromptSuffix + pageCtxStr
				if len(input.ImageIDs) > 0 {
					systemText += "\n\n**Attached image IDs** (use in create_product/update_product image_ids): " + strings.Join(input.ImageIDs, ", ") + "."
				}
				userParts := []*ai.Part{ai.NewTextPart("Query: " + input.Query)}
				for _, img := range input.ImageParts {
					if img.Data != "" {
						// data: URI — плагин googlegenai по нему вызывает uri.Data() и NewPartFromBytes (инлайн).
						// Используем NewDataPart, чтобы гарантировать обработку как data URI (NewMediaPart может уйти в URI, если префикс не совпадёт, хотя тут он явный).
						dataURI := "data:" + img.MimeType + ";base64," + img.Data
						userParts = append(userParts, ai.NewDataPart(dataURI))
					}
				}
				messages := []*ai.Message{
					ai.NewSystemTextMessage(systemText),
				}
				// Добавляем историю сообщений, если есть
				for _, msg := range input.History {
					role := ai.RoleUser
					if msg.Role == "model" || msg.Role == "assistant" {
						role = ai.RoleModel
					}
					parts := []*ai.Part{ai.NewTextPart(msg.Content)}
					if imgParts := resolveHistoryImages(ctx, msg.ImageIDs); len(imgParts) > 0 {
						parts = append(parts, imgParts...)
					}
					messages = append(messages, ai.NewMessage(role, nil, parts...))
				}
				// Добавляем текущее сообщение пользователя с картинками
				messages = append(messages, ai.NewUserMessage(userParts...))
				opts := []ai.GenerateOption{
					ai.WithMessages(messages...),
					ai.WithConfig(&genai.GenerateContentConfig{MaxOutputTokens: 2048}),
				}
				if len(productTools) > 0 {
					opts = append(opts, ai.WithTools(productTools...))
				}
				stream := genkit.GenerateStream(ctx, g, opts...)
				for v, err := range stream {
					if err != nil {
						return ProductFlowOutput{}, err
					}
					if v != nil && !v.Done && v.Chunk != nil {
						if text := v.Chunk.Text(); text != "" && sendChunk != nil {
							_ = sendChunk(ctx, text)
						}
					}
				}
				return ProductFlowOutput{}, nil
			}

			prompt := genkit.LookupPrompt(g, promptNameProductShop)
			if prompt == nil {
				return ProductFlowOutput{}, nil
			}
			historyStr := formatHistoryForPrompt(input.History)
			opts := []ai.PromptExecuteOption{
				ai.WithInput(map[string]any{
					"query":        input.Query,
					"shop_id":      input.ShopID,
					"history":      historyStr,
					"page_context": pageCtxStr,
				}),
			}
			if len(productTools) > 0 {
				opts = append(opts, ai.WithTools(productTools...))
			}
			stream := prompt.ExecuteStream(ctx, opts...)
			for v, err := range stream {
				if err != nil {
					return ProductFlowOutput{}, err
				}
				if v != nil && !v.Done && v.Chunk != nil {
					if text := v.Chunk.Text(); text != "" && sendChunk != nil {
						_ = sendChunk(ctx, text)
					}
				}
			}
			return ProductFlowOutput{}, nil
		},
	)
}
