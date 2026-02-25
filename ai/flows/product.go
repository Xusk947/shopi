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

const productSystemPromptPrefix = `Ты агент каталога товаров одного магазина. Ты создаёшь, изменяешь и удаляешь товары только в **текущем магазине**.

## Контекст магазина

- Текущий магазин для этой сессии: **`
const productSystemPromptSuffix = `**. Все операции выполняются только в нём.
- create_product, update_product и др. привязаны к этому магазину через контекст. Для **get_upload_url** всегда передавай shop_id из контекста.
- Не используй другой shop_id. Если просят что-то вне текущего магазина — вежливо откажи.

## Создание товара с опциями и вариантами (например кроссовки Nike зелёный/красный)

1. **create_product** — только title (обязательно); опционально description, tags, product_type, vendor, image_ids. Цена не задаётся — её задаёшь в вариантах.
2. **create_product_option** — добавить опцию (Цвет, Размер). name (e.g. Color), position (0,1,...), values — массив {value, image_ids}. Для каждого значения можно указать свои image_ids (приложенные пользователем media_id). Ответ инструмента содержит option_value_ids — сохрани их для шага 3.
3. **create_product_variant** — для каждого значения опции (или один Default): product_id, title (e.g. Зелёный, Красный), price, option_value_ids (id из шага 2), image_ids (уникальное изображение на вариант при наличии).

Пример: «создай кроссовки Nike зелёного и красного цвета, на каждый цвет своё фото» → create_product(title: "Кроссовки Nike") → create_product_option(name: "Цвет", values: [{value: "Зелёный", image_ids: [id1]}, {value: "Красный", image_ids: [id2]}]) → create_product_variant для каждого option_value_id с price и image_ids.

## Инструменты

- **create_product** — title (обяз.), опционально description, tags, product_type, vendor, image_ids. Без цены.
- **update_product** — product_id (обяз.), опционально title, description, tags, vendor, product_type, status, image_ids.
- **delete_product** — product_id (обяз.).
- **create_product_option** — product_id, name, position, values (каждый: value, опционально image_ids). Вернёт option_value_ids для create_product_variant.
- **create_product_variant** — product_id, title, опционально price, option_value_ids, image_ids.
- **update_product_variant** — variant_id, опционально title, price, inventory_quantity.
- **get_upload_url** / **complete_upload** — загрузка файлов, media_id подставлять в image_ids.

Действуй по запросу. **Не задавай вопросов.** Подставляй разумные значения (цена, опции) при необходимости.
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

			// Формируем контекст страницы
			pageCtxStr := ""
			if input.PageContext != nil {
				pageCtxStr = "\n\n**Контекст страницы:** " + input.PageContext.Type
				if input.PageContext.Route != "" {
					pageCtxStr += ", роут: " + input.PageContext.Route
				}
				if input.PageContext.ProductID != "" {
					pageCtxStr += ", товар: " + input.PageContext.ProductID
				}
			}

			// Мультимодальный ввод: пользователь приложил изображения — модель видит картинки и знает media ID для create_product image_ids.
			if len(input.ImageParts) > 0 {
				systemText := productSystemPromptPrefix + input.ShopID + productSystemPromptSuffix + pageCtxStr
				if len(input.ImageIDs) > 0 {
					systemText += "\n\n**Приложенные пользователем изображения.** Используй эти media_id в create_product / update_product (image_ids): " + strings.Join(input.ImageIDs, ", ") + "."
				}
				userParts := []*ai.Part{ai.NewTextPart("Запрос пользователя: " + input.Query)}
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

			opts := []ai.PromptExecuteOption{
				ai.WithInput(map[string]any{
					"query":        input.Query,
					"shop_id":      input.ShopID,
					"history":      input.History,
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
