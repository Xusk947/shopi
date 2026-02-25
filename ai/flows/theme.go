package flows

import (
	"context"
	"errors"
	"strings"

	"encore.app/ai/tools"
	"encore.app/ai/core"
	"github.com/firebase/genkit/go/ai"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
)

const themeFlowName = "design-theme"

const promptNameDesignTheme = "design-theme"

// ThemeFlowInput — вход флоу смены темы (цвета, палитра, шрифты, закругления).
type ThemeFlowInput struct {
	Query       string            `json:"query"`
	ShopID      string            `json:"shop_id,omitempty"`
	History     []core.Message    `json:"history,omitempty"`
	PageContext *core.PageContext `json:"page_context,omitempty"`
}

// ThemeFlowOutput — выход флоу (пока пустой; стрим идёт в sendChunk).
type ThemeFlowOutput struct{}

// ThemeFlow — стриминговый флоу агента темы.
type ThemeFlow = *gcore.Flow[ThemeFlowInput, ThemeFlowOutput, string]

// DefineThemeFlow создаёт стриминговый флоу: промпт design-theme + инструменты темы/палитры.
// designTools должны включать update_theme, suggest_palette (и при необходимости update_shop).
func DefineThemeFlow(g *genkit.Genkit, designTools []ai.ToolRef) ThemeFlow {
	return genkit.DefineStreamingFlow(g, themeFlowName,
		func(ctx context.Context, input ThemeFlowInput, sendChunk gcore.StreamCallback[string]) (ThemeFlowOutput, error) {
			if input.ShopID != "" {
				ctx = tools.WithShopID(ctx, input.ShopID)
			}

			prompt := genkit.LookupPrompt(g, promptNameDesignTheme)
			if prompt == nil {
				return ThemeFlowOutput{}, nil
			}

			// Добавляем контекст страницы в запрос, если он есть
			query := input.Query
			if input.PageContext != nil {
				ctxStr := "\n[Контекст страницы: " + input.PageContext.Type
				if input.PageContext.Route != "" {
					ctxStr += ", роут: " + input.PageContext.Route
				}
				if input.PageContext.ProductID != "" {
					ctxStr += ", товар: " + input.PageContext.ProductID
				}
				ctxStr += "]"
				query += ctxStr
			}

			opts := []ai.PromptExecuteOption{ai.WithInput(map[string]any{"query": query, "history": input.History})}
			if len(designTools) > 0 {
				opts = append(opts, ai.WithTools(designTools...))
			}

			var streamedText strings.Builder
			stream := prompt.ExecuteStream(ctx, opts...)
			for v, err := range stream {
				if err != nil {
					// Gemini иногда отдаёт пустой/невалидный candidate в stream-режиме.
					// Делаем одноразовый fallback на non-stream execute, чтобы не падать целым оркестратором.
					if strings.Contains(err.Error(), "no valid candidates were found in the generate response") && streamedText.Len() == 0 {
						resp, fallbackErr := prompt.Execute(ctx, opts...)
						if fallbackErr == nil {
							if text := strings.TrimSpace(resp.Text()); text != "" && sendChunk != nil {
								_ = sendChunk(ctx, text)
							}
							return ThemeFlowOutput{}, nil
						}
						return ThemeFlowOutput{}, errors.Join(err, fallbackErr)
					}
					return ThemeFlowOutput{}, err
				}
				if v != nil && !v.Done && v.Chunk != nil {
					if text := v.Chunk.Text(); text != "" && sendChunk != nil {
						streamedText.WriteString(text)
						_ = sendChunk(ctx, text)
					}
				}
			}
			return ThemeFlowOutput{}, nil
		},
	)
}
