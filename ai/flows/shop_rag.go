package flows

import (
	"context"

	"encore.app/ai/core"
	"github.com/firebase/genkit/go/ai"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

const shopRAGFlowName = "shop-rag"

const promptNameShopRAG = "shop-rag"

// ShopRAGFlowInput — вход флоу поиска/ответов по магазину (RAG).
type ShopRAGFlowInput struct {
	Query       string            `json:"query"`
	ShopID      string            `json:"shop_id,omitempty"`     // при пустом RAG ищет только по правилам/общей базе
	ImageParts  []ImagePart       `json:"image_parts,omitempty"` // инлайн-части изображений (mime+base64) для LLM
	History     []core.Message    `json:"history,omitempty"`
	PageContext *core.PageContext `json:"page_context,omitempty"`
}

// ShopRAGFlowOutput — выход флоу (стрим в sendChunk).
type ShopRAGFlowOutput struct{}

// ShopRAGFlow — стриминговый флоу: RAG по магазину + ответ на вопрос.
type ShopRAGFlow = *gcore.Flow[ShopRAGFlowInput, ShopRAGFlowOutput, string]

// DefineShopRAGFlow создаёт флоу агента «поиск по магазину + ответы». По запросу пользователя
// выполняется RAG (theme, product, rule, knowledge chunks); контекст подставляется в промпт shop-rag.
// Инструменты не используются — только поиск и генерация ответа.
const shopRAGSystemPromptPrefix = `Ты помощник по магазину. Отвечай на любые вопросы пользователя о магазине: товарах, страницах, доставке, оформлении, правилах и т.д.

Ниже приведён контекст из базы знаний магазина (страницы, товары, правила) — он подобран по смыслу запроса. Используй его для точного ответа. Если контекста нет или в нём нет ответа на вопрос — отвечай по смыслу, вежливо и кратко. Не придумывай факты из контекста: опирайся только на то, что указано.

Контекст из базы:
`

const shopRAGSystemPromptSuffix = `

Отвечай на языке пользователя, по делу, без лишних вступлений. **Не задавай встречных вопросов пользователю** — давай готовый ответ или совет по его вопросу.`

func DefineShopRAGFlow(g *genkit.Genkit) ShopRAGFlow {
	return genkit.DefineStreamingFlow(g, shopRAGFlowName,
		func(ctx context.Context, input ShopRAGFlowInput, sendChunk gcore.StreamCallback[string]) (ShopRAGFlowOutput, error) {
			ragContext := ""
			if input.Query != "" {
				rag, err := core.RetrieveForRAG(ctx, input.ShopID, input.Query, core.DefaultRAGLimits())
				if err == nil && rag != nil {
					ragContext = core.FormatRAGContext(rag, 3000)
				}
			}
			if ragContext == "" {
				ragContext = "(релевантный контекст по запросу не найден — отвечай по смыслу вопроса)"
			}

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

			// Мультимодальный ввод: изображения передаём в модель через GenerateStream с сообщениями (text + media parts).
			if len(input.ImageParts) > 0 {
				systemText := shopRAGSystemPromptPrefix + ragContext + shopRAGSystemPromptSuffix + pageCtxStr
				userParts := []*ai.Part{ai.NewTextPart("Вопрос: " + input.Query)}
				for _, img := range input.ImageParts {
					if img.Data != "" {
						// data: URI — плагин googlegenai по нему вызывает uri.Data() и NewPartFromBytes (инлайн).
						// Используем NewDataPart, чтобы гарантировать обработку как data URI.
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
				stream := genkit.GenerateStream(ctx, g, opts...)
				for v, err := range stream {
					if err != nil {
						return ShopRAGFlowOutput{}, err
					}
					if v != nil && !v.Done && v.Chunk != nil {
						if text := v.Chunk.Text(); text != "" && sendChunk != nil {
							_ = sendChunk(ctx, text)
						}
					}
				}
				return ShopRAGFlowOutput{}, nil
			}

			prompt := genkit.LookupPrompt(g, promptNameShopRAG)
			if prompt == nil {
				return ShopRAGFlowOutput{}, nil
			}

			query := input.Query + pageCtxStr

			opts := []ai.PromptExecuteOption{
				ai.WithInput(map[string]any{
					"query":       query,
					"rag_context": ragContext,
					"history":     input.History,
				}),
			}
			stream := prompt.ExecuteStream(ctx, opts...)
			for v, err := range stream {
				if err != nil {
					return ShopRAGFlowOutput{}, err
				}
				if v != nil && !v.Done && v.Chunk != nil {
					if text := v.Chunk.Text(); text != "" && sendChunk != nil {
						_ = sendChunk(ctx, text)
					}
				}
			}
			return ShopRAGFlowOutput{}, nil
		},
	)
}
