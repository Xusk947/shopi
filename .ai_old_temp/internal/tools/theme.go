package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"encore.app/ai/internal/llm"
	"encore.app/ai/internal/prompts"
	"encore.app/shops"
	"github.com/tmc/langchaingo/llms"
)

// UpdateThemeTool updates a shop's theme colors and fonts.
type UpdateThemeTool struct {
	Ctx             context.Context
	ShopID          string
	OnEntityUpdated OnEntityUpdated
}

func (t *UpdateThemeTool) Name() string { return "update_theme" }

func (t *UpdateThemeTool) Description() string {
	return "Updates shop theme (colors, fonts). Input JSON: {\"primary_color\": \"#hex\", \"background_color\": \"#hex\", \"accent_color\": \"#hex\", \"text_color\": \"#hex\", \"text_muted_color\": \"#hex\", \"font_heading\": \"...\", \"font_body\": \"...\", \"border_radius\": \"0.5rem\"}. All optional."
}

func (t *UpdateThemeTool) Call(ctx context.Context, input string) (string, error) {
	var params shops.UpdateThemeParams
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	_, err := shops.UpdateTheme(t.Ctx, t.ShopID, &params)
	if err != nil {
		return "", fmt.Errorf("failed to update theme: %v", err)
	}
	if t.OnEntityUpdated != nil {
		t.OnEntityUpdated("theme", t.ShopID)
	}
	return "Theme updated successfully.", nil
}

// UpdateThemePageTool updates a theme page MDX by route.
type UpdateThemePageTool struct {
	Ctx    context.Context
	ShopID string
}

func (t *UpdateThemePageTool) Name() string { return "update_theme_page" }

func (t *UpdateThemePageTool) Description() string {
	return "Updates a theme page's MDX. Input JSON: {\"route\": \"/products\", \"name\": \"Products\", \"mdx_body\": \"...\"}. Requires shop's theme name (resolved from shop_id)."
}

func (t *UpdateThemePageTool) Call(ctx context.Context, input string) (string, error) {
	var params shops.UpdateThemePageParams
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.Route == "" || params.MdxBody == "" {
		return "", fmt.Errorf("route and mdx_body are required")
	}
	themeResp, err := shops.GetShopThemeName(t.Ctx, t.ShopID)
	if err != nil {
		return "", fmt.Errorf("failed to get theme name: %v", err)
	}
	_, err = shops.UpdateThemePage(t.Ctx, themeResp.ThemeName, &params)
	if err != nil {
		return "", fmt.Errorf("failed to update theme page: %v", err)
	}
	return "Theme page updated successfully.", nil
}

// UpdateThemeComponentTool updates a theme component's MDX by key.
type UpdateThemeComponentTool struct {
	Ctx    context.Context
	ShopID string
}

func (t *UpdateThemeComponentTool) Name() string { return "update_theme_component" }

func (t *UpdateThemeComponentTool) Description() string {
	return "Updates a theme component's MDX. Input JSON: {\"component_key\": \"shop/header\", \"mdx_body\": \"...\"}."
}

func (t *UpdateThemeComponentTool) Call(ctx context.Context, input string) (string, error) {
	var params shops.UpdateThemeComponentParams
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.ComponentKey == "" || params.MdxBody == "" {
		return "", fmt.Errorf("component_key and mdx_body are required")
	}
	themeResp, err := shops.GetShopThemeName(t.Ctx, t.ShopID)
	if err != nil {
		return "", fmt.Errorf("failed to get theme name: %v", err)
	}
	_, err = shops.UpdateThemeComponent(t.Ctx, themeResp.ThemeName, &params)
	if err != nil {
		return "", fmt.Errorf("failed to update theme component: %v", err)
	}
	return "Theme component updated successfully.", nil
}

// SuggestPaletteTool suggests a color palette using LLM; returns JSON array of hex codes.
type SuggestPaletteTool struct {
	Ctx context.Context
}

func (t *SuggestPaletteTool) Name() string { return "suggest_palette" }

func (t *SuggestPaletteTool) Description() string {
	return "Suggests 5 color hex codes for a given description or style. Input JSON: {\"description\": \"minimal dark theme\"} or {\"current_hexes\": [\"#111\", \"#fff\"]}. Returns JSON array of 5 hex strings to use with update_theme."
}

func (t *SuggestPaletteTool) Call(ctx context.Context, input string) (string, error) {
	var in struct {
		Description string   `json:"description"`
		CurrentHex  []string `json:"current_hexes"`
	}
	_ = json.Unmarshal([]byte(input), &in)
	prompt := prompts.PaletteSuggestionPrompt
	if in.Description != "" {
		prompt += fmt.Sprintf(prompts.PaletteSuggestionStyle, in.Description)
	}
	if len(in.CurrentHex) > 0 {
		prompt += fmt.Sprintf(prompts.PaletteSuggestionCurrent, strings.Join(in.CurrentHex, ", "))
	}
	prompt += prompts.PaletteSuggestionFormat
	// Backend selects the best available LLM provider automatically
	llmInstance, err := llm.SelectAndCreateLLM(t.Ctx)
	if err != nil {
		return "", fmt.Errorf("no LLM available for palette suggestion: %v", err)
	}
	out, err := llms.GenerateFromSinglePrompt(t.Ctx, llmInstance, prompt)
	if err != nil {
		return "", fmt.Errorf("LLM suggestion failed: %v", err)
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return "", fmt.Errorf("empty LLM response")
	}
	return out, nil
}
