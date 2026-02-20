package tools

import (
	"fmt"
	"strings"

	"encore.app/shops"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

// UpdateThemeInput — вход для update_theme. Все поля опциональны (обновляются только переданные).
type UpdateThemeInput struct {
	PrimaryColor    string `json:"primary_color,omitempty" jsonschema_description:"Primary brand color (hex, e.g. #111111)"`
	BackgroundColor string `json:"background_color,omitempty" jsonschema_description:"Background color (hex)"`
	AccentColor     string `json:"accent_color,omitempty" jsonschema_description:"Accent color (hex)"`
	TextColor       string `json:"text_color,omitempty" jsonschema_description:"Main text color (hex)"`
	TextMutedColor  string `json:"text_muted_color,omitempty" jsonschema_description:"Muted/secondary text color (hex)"`
	FontHeading     string `json:"font_heading,omitempty" jsonschema_description:"Font for headings (CSS font-family)"`
	FontBody        string `json:"font_body,omitempty" jsonschema_description:"Font for body text"`
	BorderRadius    string `json:"border_radius,omitempty" jsonschema_description:"Border radius (e.g. 0.5rem)"`
}

// UpdateThemePageInput — вход для update_theme_page.
type UpdateThemePageInput struct {
	Route   string `json:"route" jsonschema_description:"Page route (e.g. /products, /about)"`
	Name    string `json:"name" jsonschema_description:"Page display name"`
	MdxBody string `json:"mdx_body" jsonschema_description:"MDX content of the page"`
}

// GetThemePageInput — вход для get_theme_page.
type GetThemePageInput struct {
	Route string `json:"route" jsonschema_description:"Page route (e.g. /products, /about)"`
}

// GetThemeComponentInput — вход для get_theme_component.
type GetThemeComponentInput struct {
	ComponentKey string `json:"component_key" jsonschema_description:"Component key (e.g. shop/header)"`
}

// UpdateThemeComponentInput — вход для update_theme_component.
type UpdateThemeComponentInput struct {
	ComponentKey string `json:"component_key" jsonschema_description:"Component key (e.g. shop/header)"`
	MdxBody      string `json:"mdx_body" jsonschema_description:"MDX content of the component"`
}

// SuggestPaletteInput — вход для suggest_palette. Оба поля опциональны: либо описание стиля, либо текущие hex-цвета для доработки палитры.
type SuggestPaletteInput struct {
	Description string   `json:"description,omitempty" jsonschema_description:"Style or mood (e.g. pink website, minimal dark theme). Use when user wants a new palette by description."`
	CurrentHex  []string `json:"current_hexes,omitempty" jsonschema_description:"Current hex colors to complement or improve. Optional; use when refining existing palette."`
}

func registerThemeTools(g *genkit.Genkit) []ai.ToolRef {
	updateTheme := genkit.DefineTool(g, "update_theme",
		"Updates the shop theme (colors, fonts). All fields optional. Use hex for colors (e.g. #111111). Use suggest_palette first if user wants color suggestions.",
		func(tc *ai.ToolContext, in UpdateThemeInput) (string, error) {
			shopID := ShopIDFromContext(tc.Context)
			if shopID == "" {
				return "", fmt.Errorf("shop_id is required in context")
			}
			params := &shops.UpdateThemeParams{}
			if in.PrimaryColor != "" {
				params.PrimaryColor = &in.PrimaryColor
			}
			if in.BackgroundColor != "" {
				params.BackgroundColor = &in.BackgroundColor
			}
			if in.AccentColor != "" {
				params.AccentColor = &in.AccentColor
			}
			if in.TextColor != "" {
				params.TextColor = &in.TextColor
			}
			if in.TextMutedColor != "" {
				params.TextMutedColor = &in.TextMutedColor
			}
			if in.FontHeading != "" {
				params.FontHeading = &in.FontHeading
			}
			if in.FontBody != "" {
				params.FontBody = &in.FontBody
			}
			if in.BorderRadius != "" {
				params.BorderRadius = &in.BorderRadius
			}
			_, err := shops.UpdateTheme(tc.Context, shopID, params)
			if err != nil {
				return "", fmt.Errorf("update theme: %w", err)
			}
			return "Theme updated successfully.", nil
		},
	)

	updateThemePage := genkit.DefineTool(g, "update_theme_page",
		"Updates a theme page's MDX content by route. Use for editing storefront pages like /products or /about. Requires route and mdx_body.",
		func(tc *ai.ToolContext, in UpdateThemePageInput) (string, error) {
			shopID := ShopIDFromContext(tc.Context)
			if shopID == "" {
				return "", fmt.Errorf("shop_id is required in context")
			}
			if in.Route == "" || in.MdxBody == "" {
				return "", fmt.Errorf("route and mdx_body are required")
			}
			themeResp, err := shops.GetShopThemeName(tc.Context, shopID)
			if err != nil {
				return "", fmt.Errorf("get theme name: %w", err)
			}
			params := &shops.UpdateThemePageParams{Route: in.Route, Name: in.Name, MdxBody: in.MdxBody}
			_, err = shops.UpdateThemePage(tc.Context, themeResp.ThemeName, params)
			if err != nil {
				return "", fmt.Errorf("update theme page: %w", err)
			}
			return "Theme page updated successfully.", nil
		},
	)

	getThemePage := genkit.DefineTool(g, "get_theme_page",
		"Gets a theme page's MDX content by route. Use before updating to see current content. Input: route (e.g. /products).",
		func(tc *ai.ToolContext, in GetThemePageInput) (string, error) {
			shopID := ShopIDFromContext(tc.Context)
			if shopID == "" {
				return "", fmt.Errorf("shop_id is required in context")
			}
			if in.Route == "" {
				return "", fmt.Errorf("route is required")
			}
			themeResp, err := shops.GetShopThemeName(tc.Context, shopID)
			if err != nil {
				return "", fmt.Errorf("get theme name: %w", err)
			}
			page, err := shops.GetThemePage(tc.Context, themeResp.ThemeName, in.Route)
			if err != nil {
				return "", fmt.Errorf("get theme page: %w", err)
			}
			return page.MdxBody, nil
		},
	)

	updateThemeComponent := genkit.DefineTool(g, "update_theme_component",
		"Updates a theme component's MDX by key (e.g. shop/header). Requires component_key and mdx_body.",
		func(tc *ai.ToolContext, in UpdateThemeComponentInput) (string, error) {
			shopID := ShopIDFromContext(tc.Context)
			if shopID == "" {
				return "", fmt.Errorf("shop_id is required in context")
			}
			if in.ComponentKey == "" || in.MdxBody == "" {
				return "", fmt.Errorf("component_key and mdx_body are required")
			}
			themeResp, err := shops.GetShopThemeName(tc.Context, shopID)
			if err != nil {
				return "", fmt.Errorf("get theme name: %w", err)
			}
			params := &shops.UpdateThemeComponentParams{ComponentKey: in.ComponentKey, MdxBody: in.MdxBody}
			_, err = shops.UpdateThemeComponent(tc.Context, themeResp.ThemeName, params)
			if err != nil {
				return "", fmt.Errorf("update theme component: %w", err)
			}
			return "Theme component updated successfully.", nil
		},
	)

	getThemeComponent := genkit.DefineTool(g, "get_theme_component",
		"Gets a theme component's MDX by key (e.g. shop/header). Use before updating. Input: component_key.",
		func(tc *ai.ToolContext, in GetThemeComponentInput) (string, error) {
			shopID := ShopIDFromContext(tc.Context)
			if shopID == "" {
				return "", fmt.Errorf("shop_id is required in context")
			}
			if in.ComponentKey == "" {
				return "", fmt.Errorf("component_key is required")
			}
			themeResp, err := shops.GetShopThemeName(tc.Context, shopID)
			if err != nil {
				return "", fmt.Errorf("get theme name: %w", err)
			}
			comp, err := shops.GetThemeComponent(tc.Context, themeResp.ThemeName, in.ComponentKey)
			if err != nil {
				return "", fmt.Errorf("get theme component: %w", err)
			}
			return comp.MdxBody, nil
		},
	)

	// suggest_palette uses the same Genkit instance to generate LLM response
	suggestPalette := genkit.DefineTool(g, "suggest_palette",
		"Suggests 5 color hex codes for a theme. Input: description (e.g. minimal dark theme) or current_hexes to get complementary colors. Returns JSON array of 5 hex strings to use with update_theme.",
		func(tc *ai.ToolContext, in SuggestPaletteInput) (string, error) {
			prompt := "Suggest exactly 5 color hex codes (e.g. #111111, #ffffff) for a storefront theme. "
			if in.Description != "" {
				prompt += "Style: " + in.Description + ". "
			}
			if len(in.CurrentHex) > 0 {
				prompt += "Current colors: " + strings.Join(in.CurrentHex, ", ") + ". Suggest complementary or improved palette. "
			}
			prompt += "Reply with only a JSON array of 5 strings, e.g. [\"#hex1\", \"#hex2\", \"#hex3\", \"#hex4\", \"#hex5\"]."
			// Лимит 1024: у моделей с «мышлением» (thoughts) часть токенов уходит на reasoning;
			// 256 не хватало — ответ обрезался на первом же hex (finishReason: MAX_TOKENS).
			resp, err := genkit.Generate(tc.Context, g,
				ai.WithPrompt(prompt),
				ai.WithConfig(&genai.GenerateContentConfig{MaxOutputTokens: int32(1024)}),
			)
			if err != nil {
				return "", fmt.Errorf("palette suggestion: %w", err)
			}
			out := strings.TrimSpace(resp.Text())
			if out == "" {
				return "", fmt.Errorf("empty response from palette suggestion")
			}
			return out, nil
		},
	)

	return []ai.ToolRef{updateTheme, updateThemePage, getThemePage, updateThemeComponent, getThemeComponent, suggestPalette}
}
