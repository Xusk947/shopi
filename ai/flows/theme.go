package flows

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"encore.app/ai/core"
	"encore.app/ai/tools"
	"encore.app/shops"
	"github.com/firebase/genkit/go/ai"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
)

const themeFlowName = "design-theme"

const promptNameDesignTheme = "design-theme"

// ThemeFlowInput is the input for the theme design flow (colors, palette, fonts, radius).
type ThemeFlowInput struct {
	Query       string            `json:"query"`
	ShopID      string            `json:"shop_id,omitempty"`
	History     []core.Message    `json:"history,omitempty"`
	PageContext *core.PageContext `json:"page_context,omitempty"`
}

// ThemeFlowOutput is the flow output (currently empty; streaming happens via sendChunk).
type ThemeFlowOutput struct{}

// ThemeFlow is the streaming flow for the theme agent.
type ThemeFlow = *gcore.Flow[ThemeFlowInput, ThemeFlowOutput, string]

// DefineThemeFlow creates the streaming flow: design-theme prompt + theme/palette tools.
// designTools should include update_theme, suggest_palette (and optionally update_shop).
func DefineThemeFlow(g *genkit.Genkit, designTools []ai.ToolRef) ThemeFlow {
	return genkit.DefineStreamingFlow(g, themeFlowName,
		func(ctx context.Context, input ThemeFlowInput, sendChunk gcore.StreamCallback[string]) (ThemeFlowOutput, error) {
			if input.ShopID != "" {
				ctx = tools.WithShopID(ctx, input.ShopID)
			}

			// So the AI can fix MDX/component errors (e.g. "Expected component `Products` to be defined").
			query := input.Query
			if input.ShopID != "" {
				if resp, err := shops.GetThemeRenderError(ctx, input.ShopID); err == nil && resp != nil && resp.Message != nil && *resp.Message != "" {
					query = fmt.Sprintf("[Theme preview reported this error -  please fix it:\n%s]\n\n%s", *resp.Message, query)
				}
			}

			prompt := genkit.LookupPrompt(g, promptNameDesignTheme)
			if prompt == nil {
				return ThemeFlowOutput{}, nil
			}

			// Add page context to the query when present
			if input.PageContext != nil {
				ctxStr := "\n[Page context: " + input.PageContext.Type
				if input.PageContext.Route != "" {
					ctxStr += ", route: " + input.PageContext.Route
				}
				if input.PageContext.ProductID != "" {
					ctxStr += ", product: " + input.PageContext.ProductID
				}
				ctxStr += "]"
				query += ctxStr
			}

			opts := []ai.PromptExecuteOption{
				ai.WithInput(map[string]any{"query": query, "history": input.History}),
				ai.WithMaxTurns(20), // allow more tool rounds (get_theme_*, update_theme_*, upsert_theme_translation, etc.)
			}
			if len(designTools) > 0 {
				opts = append(opts, ai.WithTools(designTools...))
			}

			var streamedText strings.Builder
			stream := prompt.ExecuteStream(ctx, opts...)
			for v, err := range stream {
				if err != nil {
					noValidCandidates := strings.Contains(err.Error(), "no valid candidates were found in the generate response")
					if noValidCandidates && streamedText.Len() > 0 {
						// Partial response was already streamed; treat as success so the flow doesn't fail.
						return ThemeFlowOutput{}, nil
					}
					if noValidCandidates && streamedText.Len() == 0 {
						// Some models may return an empty/invalid candidate in streaming mode.
						// Fall back to non-stream execute (same agentic loop with tools).
						resp, fallbackErr := prompt.Execute(ctx, opts...)
						if fallbackErr == nil {
							if text := strings.TrimSpace(resp.Text()); text != "" && sendChunk != nil {
								_ = sendChunk(ctx, text)
							}
							return ThemeFlowOutput{}, nil
						}
						// Fallback also failed -  return a short message and propagate the error.
						if sendChunk != nil {
							_ = sendChunk(ctx, "Couldn't complete the design change. Please try again or rephrase.")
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
