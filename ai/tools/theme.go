package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"encore.app/ai/core"
	"encore.app/shops"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

func isNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "not_found") || strings.Contains(s, "not found")
}

// UpdateThemeInput is the input for update_theme. All fields are optional (only provided fields are updated).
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

// UpdateThemePageInput is the input for update_theme_page.
type UpdateThemePageInput struct {
	Route   string `json:"route" jsonschema_description:"Page route (e.g. /products, /about)"`
	Name    string `json:"name,omitempty" jsonschema_description:"Optional human-readable page title for the UI (e.g. Products, Cart, Home). Do not use tool names like get_theme_page."`
	MdxBody string `json:"mdx_body" jsonschema_description:"MDX content of the page"`
}

// GetThemePageInput is the input for get_theme_page.
type GetThemePageInput struct {
	Route string `json:"route" jsonschema_description:"Page route (e.g. /products, /about)"`
}

// GetThemeComponentInput is the input for get_theme_component.
type GetThemeComponentInput struct {
	ComponentKey string `json:"component_key" jsonschema_description:"Component key (e.g. shop/header)"`
}

// UpdateThemeComponentInput is the input for update_theme_component.
type UpdateThemeComponentInput struct {
	ComponentKey string `json:"component_key" jsonschema_description:"Component key (e.g. shop/header)"`
	MdxBody      string `json:"mdx_body" jsonschema_description:"MDX content of the component"`
}

// SuggestPaletteInput is the input for suggest_palette. Both fields are optional: either a style description or current hex colors to refine.
type SuggestPaletteInput struct {
	Description string   `json:"description,omitempty" jsonschema_description:"Style or mood (e.g. pink website, minimal dark theme). Use when user wants a new palette by description."`
	CurrentHex  []string `json:"current_hexes,omitempty" jsonschema_description:"Current hex colors to complement or improve. Optional; use when refining existing palette."`
}

// ListGoogleFontsInput is the input for list_google_fonts.
type ListGoogleFontsInput struct {
	Query string `json:"query,omitempty" jsonschema_description:"Optional search query, e.g. inter, serif, mono"`
	Limit int    `json:"limit,omitempty" jsonschema_description:"Optional max number of fonts to return (default 100, max 200)"`
}

// UpsertThemeTranslationInput is the input for upsert_theme_translation.
type UpsertThemeTranslationInput struct {
	Locale string `json:"locale" jsonschema_description:"Locale code (e.g. en, ru)"`
	Key    string `json:"key" jsonschema_description:"Translation key (e.g. shop.cta or component.banner.title)"`
	Value  string `json:"value" jsonschema_description:"Translated text for this locale"`
}

// Must mirror frontend FontPicker list for parity with manual UX.
var googleFontsCatalog = []string{
	"Inter", "Roboto", "Open Sans", "Lato", "Montserrat", "Poppins", "Raleway",
	"Oswald", "Nunito", "Playfair Display", "Merriweather", "Ubuntu", "PT Sans",
	"Noto Sans", "Source Sans 3", "Lora", "Work Sans", "Rubik", "DM Sans",
	"Josefin Sans", "Barlow", "Nunito Sans", "Fira Sans", "Quicksand", "Mulish",
	"Heebo", "Inconsolata", "Kanit", "Bitter", "Titillium Web", "Cabin",
	"EB Garamond", "IBM Plex Sans", "Space Grotesk", "Exo 2", "Jost", "Outfit",
	"Arimo", "Libre Baskerville", "PT Serif", "Anton", "Bebas Neue", "DM Serif Display",
	"Crimson Text", "Spectral", "Cormorant Garamond", "Libre Franklin", "Mukta",
	"Hind", "Karla", "Muli", "Oxygen", "Source Serif 4", "Pacifico", "Dancing Script",
	"Comfortaa", "Varela Round", "Zilla Slab", "Arvo", "Dosis", "Yanone Kaffeesatz",
	"Abel", "Signika", "Catamaran", "Noto Serif", "Neuton", "Vollkorn", "Cinzel",
	"Rokkitt", "Fjord One", "Aleo", "Cardo", "Alegreya", "Alegreya Sans",
	"Quattrocento", "Quattrocento Sans", "Gentium Plus", "Domine", "Faustina",
	"Sora", "Manrope", "Plus Jakarta Sans", "Be Vietnam Pro", "Lexend",
	"Albert Sans", "Figtree", "Bricolage Grotesque", "Fraunces", "Archivo",
	"Chivo", "Epilogue", "Urbanist", "Familjen Grotesk",
}

func registerThemeTools(g *genkit.Genkit) []ai.ToolRef {
	updateTheme := genkit.DefineTool(g, "update_theme",
		"Updates the shop theme (colors, fonts). All fields optional. Use hex for colors (e.g. #111111). Use suggest_palette first if user wants color suggestions.",
		func(tc *ai.ToolContext, in UpdateThemeInput) (string, error) {
			inputStr, _ := json.Marshal(in)
			core.NotifyToolStart(tc.Context, "update_theme", string(inputStr))
			shopID := ShopIDFromContext(tc.Context)
			if shopID == "" {
				core.NotifyToolResult(tc.Context, "update_theme", "shop_id is required in context")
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
				core.NotifyToolResult(tc.Context, "update_theme", err.Error())
				return "", fmt.Errorf("update theme: %w", err)
			}
			result := "Theme updated successfully."
			core.NotifyToolResult(tc.Context, "update_theme", result)
			return result, nil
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
				if isNotFoundErr(err) {
					return "Theme page not found for this route. Try another route (e.g. /, /products, /about) or edit a component via get_theme_component.", nil
				}
				return "", fmt.Errorf("get theme page: %w", err)
			}
			return page.MdxBody, nil
		},
	)

	updateThemeComponent := genkit.DefineTool(g, "update_theme_component",
		"Creates or updates a theme component's MDX by key (e.g. shop/header). Use for both new and existing components. Requires component_key and mdx_body. Saves to the backend so the component persists after reload.",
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
			updateParams := &shops.UpdateThemeComponentParams{ComponentKey: in.ComponentKey, MdxBody: in.MdxBody}
			_, err = shops.UpdateThemeComponent(tc.Context, themeResp.ThemeName, updateParams)
			if err != nil {
				if isNotFoundErr(err) {
					addParams := &shops.AddThemeComponentParams{ComponentKey: in.ComponentKey, MdxBody: in.MdxBody}
					_, addErr := shops.AddThemeComponent(tc.Context, themeResp.ThemeName, addParams)
					if addErr != nil {
						return "", fmt.Errorf("add theme component: %w", addErr)
					}
					return "Theme component created and saved successfully.", nil
				}
				return "", fmt.Errorf("update theme component: %w", err)
			}
			return "Theme component updated and saved successfully.", nil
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
				if isNotFoundErr(err) {
					return "Theme component not found for this key. Try another key (e.g. shop/header, shop/footer) or use get_theme_page for route-level edits.", nil
				}
				return "", fmt.Errorf("get theme component: %w", err)
			}
			return comp.MdxBody, nil
		},
	)

	// suggest_palette uses the same Genkit instance to generate LLM response
	suggestPalette := genkit.DefineTool(g, "suggest_palette",
		"Suggests 5 color hex codes for a theme. Input: description (e.g. minimal dark theme) or current_hexes to get complementary colors. Returns JSON array of 5 hex strings to use with update_theme.",
		func(tc *ai.ToolContext, in SuggestPaletteInput) (string, error) {
			prompt := "Suggest exactly 5 color hex codes for a storefront theme that looks premium, not cheap. " +
				"Rules: (1) Use muted, complex shades- no pure RGB (e.g. wine/terracotta instead of red, deep indigo instead of pure blue, ivory instead of #ffffff). " +
				"(2) Prefer monochrome (one hue + shades), or achromatic + one accent, or analogous (neighboring hues). " +
				"(3) Follow 60-30-10: ~60% neutral background, ~30% secondary, ~10% accent for CTAs only. " +
				"(4) Colors should feel calm and allow breathing space. "
			if in.Description != "" {
				prompt += "Style: " + in.Description + ". "
			}
			if len(in.CurrentHex) > 0 {
				prompt += "Current colors: " + strings.Join(in.CurrentHex, ", ") + ". Suggest complementary or improved palette (keep muted/premium). "
			}
			prompt += "Reply with only a JSON array of 5 strings, e.g. [\"#hex1\", \"#hex2\", \"#hex3\", \"#hex4\", \"#hex5\"]."
			// Limit 1024: on models with "thoughts", some tokens go to reasoning;
			// 256 was not enough -  the response got cut off on the first hex (finishReason: MAX_TOKENS).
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

	listGoogleFonts := genkit.DefineTool(g, "list_google_fonts",
		"Returns available Google Fonts for theme editing (same catalog as the manual FontPicker in editor). Optional: query and limit.",
		func(tc *ai.ToolContext, in ListGoogleFontsInput) (string, error) {
			limit := in.Limit
			if limit <= 0 {
				limit = 100
			}
			if limit > 200 {
				limit = 200
			}
			query := strings.TrimSpace(strings.ToLower(in.Query))
			items := make([]string, 0, len(googleFontsCatalog))
			for _, f := range googleFontsCatalog {
				if query == "" || strings.Contains(strings.ToLower(f), query) {
					items = append(items, f)
				}
			}
			if len(items) > limit {
				items = items[:limit]
			}
			return strings.Join(items, ", "), nil
		},
	)

	upsertThemeTranslation := genkit.DefineTool(g, "upsert_theme_translation",
		"Adds or updates one translation for the shop's theme. Use when you add new user-visible text in MDX: first use t('key') in the component, then call this for each locale (e.g. en and ru) with the same key. Required: locale, key, value.",
		func(tc *ai.ToolContext, in UpsertThemeTranslationInput) (string, error) {
			shopID := ShopIDFromContext(tc.Context)
			if shopID == "" {
				return "", fmt.Errorf("shop_id is required in context")
			}
			if in.Locale == "" || in.Key == "" {
				return "", fmt.Errorf("locale and key are required")
			}
			themeResp, err := shops.GetShopThemeName(tc.Context, shopID)
			if err != nil {
				return "", fmt.Errorf("get theme name: %w", err)
			}
			params := &shops.UpsertThemeTranslationParams{Key: in.Key, Value: in.Value}
			_, err = shops.UpsertThemeTranslation(tc.Context, themeResp.ThemeName, in.Locale, params)
			if err != nil {
				return "", fmt.Errorf("upsert theme translation: %w", err)
			}
			return fmt.Sprintf("Translation %q for locale %q saved.", in.Key, in.Locale), nil
		},
	)

	return []ai.ToolRef{
		updateTheme,
		updateThemePage,
		getThemePage,
		updateThemeComponent,
		getThemeComponent,
		suggestPalette,
		listGoogleFonts,
		upsertThemeTranslation,
	}
}
