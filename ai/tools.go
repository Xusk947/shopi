package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"encore.app/media"
	"encore.app/products"
	"encore.app/shops"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/tools"
)

// ShopTools defines the tools available to the AI agent.
type ShopTools struct {
	ctx context.Context
}

func NewShopTools(ctx context.Context) *ShopTools {
	return &ShopTools{ctx: ctx}
}

// CreateShopTool creates a new shop.
type CreateShopTool struct {
	ctx context.Context
}

func (t *CreateShopTool) Name() string {
	return "create_shop"
}

func (t *CreateShopTool) Description() string {
	return "Creates a new shop. Input should be a JSON string with 'name', 'description', and optionally 'slug'."
}

func (t *CreateShopTool) Call(ctx context.Context, input string) (string, error) {
	var params shops.CreateShopParams
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}

	resp, err := shops.CreateShop(t.ctx, &params)
	if err != nil {
		return "", fmt.Errorf("failed to create shop: %v", err)
	}

	return fmt.Sprintf("Shop created successfully: ID=%s, Name=%s, Slug=%s", resp.Shop.ID, resp.Shop.Name, resp.Shop.Slug), nil
}

// CreateProductTool creates a new product.
type CreateProductTool struct {
	ctx    context.Context
	shopID string
}

func (t *CreateProductTool) Name() string {
	return "create_product"
}

func (t *CreateProductTool) Description() string {
	return "Creates a new product in the shop. Input should be a JSON string with 'title', 'description', 'price', and optionally 'tags', 'product_type', 'vendor'."
}

func (t *CreateProductTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Price       float64  `json:"price"`
		Tags        []string `json:"tags"`
		ProductType string   `json:"product_type"`
		Vendor      string   `json:"vendor"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}

	prodResp, err := products.CreateProduct(t.ctx, &products.CreateProductParams{
		ShopID:      t.shopID,
		Title:       params.Title,
		Description: &params.Description,
		ProductType: &params.ProductType,
		Vendor:      &params.Vendor,
		Tags:        params.Tags,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create product: %v", err)
	}

	price := params.Price
	_, err = products.CreateVariant(t.ctx, prodResp.Product.ID, &products.CreateVariantParams{
		ProductID: prodResp.Product.ID,
		Title:     "Default",
		Price:     &price,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create product variant: %v", err)
	}

	return fmt.Sprintf("Product '%s' created successfully with ID=%s", prodResp.Product.Title, prodResp.Product.ID), nil
}

// UpdateShopTool updates a shop's name, description, or logo.
type UpdateShopTool struct {
	ctx    context.Context
	shopID string
}

func (t *UpdateShopTool) Name() string { return "update_shop" }

func (t *UpdateShopTool) Description() string {
	return "Updates a shop. Input JSON: {\"name\": \"...\", \"description\": \"...\", \"logo_url\": \"...\"}. All fields optional."
}

func (t *UpdateShopTool) Call(ctx context.Context, input string) (string, error) {
	var params shops.UpdateShopParams
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	_, err := shops.UpdateShop(t.ctx, t.shopID, &params)
	if err != nil {
		return "", fmt.Errorf("failed to update shop: %v", err)
	}
	return "Shop updated successfully.", nil
}

// UpdateProductTool updates a product (title, description, images, etc.).
type UpdateProductTool struct {
	ctx context.Context
}

func (t *UpdateProductTool) Name() string { return "update_product" }

func (t *UpdateProductTool) Description() string {
	return "Updates a product. Input JSON: {\"product_id\": \"...\", \"title\": \"...\", \"description\": \"...\", \"image_ids\": [\"id1\", ...]}. All except product_id optional."
}

func (t *UpdateProductTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		ProductID   string   `json:"product_id"`
		Title       *string  `json:"title"`
		Description *string  `json:"description"`
		ImageIDs    []string `json:"image_ids"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.ProductID == "" {
		return "", fmt.Errorf("product_id is required")
	}
	up := products.UpdateProductParams{
		Title:       params.Title,
		Description: params.Description,
		ImageIDs:    params.ImageIDs,
	}
	if len(params.ImageIDs) == 0 {
		up.ImageIDs = nil
	} else {
		up.ImageIDs = params.ImageIDs
	}
	_, err := products.UpdateProduct(t.ctx, params.ProductID, &up)
	if err != nil {
		return "", fmt.Errorf("failed to update product: %v", err)
	}
	return "Product updated successfully.", nil
}

// UpdateThemeTool updates a shop's theme colors and fonts.
type UpdateThemeTool struct {
	ctx    context.Context
	shopID string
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
	_, err := shops.UpdateTheme(t.ctx, t.shopID, &params)
	if err != nil {
		return "", fmt.Errorf("failed to update theme: %v", err)
	}
	return "Theme updated successfully.", nil
}

// UpdateThemePageTool updates a theme page MDX by route.
type UpdateThemePageTool struct {
	ctx    context.Context
	shopID string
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
	themeResp, err := shops.GetShopThemeName(t.ctx, t.shopID)
	if err != nil {
		return "", fmt.Errorf("failed to get theme name: %v", err)
	}
	_, err = shops.UpdateThemePage(t.ctx, themeResp.ThemeName, &params)
	if err != nil {
		return "", fmt.Errorf("failed to update theme page: %v", err)
	}
	return "Theme page updated successfully.", nil
}

// UpdateThemeComponentTool updates a theme component's MDX by key.
type UpdateThemeComponentTool struct {
	ctx    context.Context
	shopID string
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
	themeResp, err := shops.GetShopThemeName(t.ctx, t.shopID)
	if err != nil {
		return "", fmt.Errorf("failed to get theme name: %v", err)
	}
	_, err = shops.UpdateThemeComponent(t.ctx, themeResp.ThemeName, &params)
	if err != nil {
		return "", fmt.Errorf("failed to update theme component: %v", err)
	}
	return "Theme component updated successfully.", nil
}

// SuggestPaletteTool suggests a color palette using LLM; returns JSON array of hex codes.
type SuggestPaletteTool struct {
	ctx context.Context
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
	prompt := "Suggest exactly 5 color hex codes (e.g. #111111, #ffffff) for a storefront theme. "
	if in.Description != "" {
		prompt += "Style: " + in.Description + ". "
	}
	if len(in.CurrentHex) > 0 {
		prompt += "Current colors: " + strings.Join(in.CurrentHex, ", ") + ". Suggest complementary or improved palette. "
	}
	prompt += "Reply with only a JSON array of 5 strings, e.g. [\"#hex1\", \"#hex2\", \"#hex3\", \"#hex4\", \"#hex5\"]."
	llm, err := NewLLM(t.ctx, ProviderOpenAI, "")
	if err != nil {
		llm, err = NewLLM(t.ctx, ProviderGemini, "")
	}
	if err != nil {
		return "", fmt.Errorf("no LLM available for palette suggestion: %v", err)
	}
	out, err := llms.GenerateFromSinglePrompt(t.ctx, llm, prompt)
	if err != nil {
		return "", fmt.Errorf("LLM suggestion failed: %v", err)
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return "", fmt.Errorf("empty LLM response")
	}
	return out, nil
}

// GetUploadURLTool returns a presigned URL for uploading an image (for shop logo or product images).
type GetUploadURLTool struct {
	ctx context.Context
}

func (t *GetUploadURLTool) Name() string { return "get_upload_url" }

func (t *GetUploadURLTool) Description() string {
	return "Gets a presigned upload URL for a file. Input JSON: {\"shop_id\": \"...\", \"filename\": \"image.png\", \"mime_type\": \"image/png\", \"file_size\": 12345}. Returns upload_url and session_id (use session_id with complete_upload to get media_id for update_shop logo_url or update_product image_ids)."
}

func (t *GetUploadURLTool) Call(ctx context.Context, input string) (string, error) {
	var params media.CreateUploadURLParams
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.ShopID == "" || params.Filename == "" || params.FileSize <= 0 {
		return "", fmt.Errorf("shop_id, filename, and file_size are required")
	}
	if params.MimeType == "" {
		params.MimeType = "image/png"
	}
	resp, err := media.CreateUploadURL(t.ctx, &params)
	if err != nil {
		return "", fmt.Errorf("failed to create upload URL: %v", err)
	}
	b, _ := json.Marshal(map[string]string{
		"upload_url": resp.UploadURL,
		"session_id": resp.SessionID,
	})
	return string(b), nil
}

func GetAgentTools(ctx context.Context, shopID string) []tools.Tool {
	list := []tools.Tool{
		&CreateShopTool{ctx: ctx},
		&CreateProductTool{ctx: ctx, shopID: shopID},
		&UpdateShopTool{ctx: ctx, shopID: shopID},
		&UpdateProductTool{ctx: ctx},
		&UpdateThemeTool{ctx: ctx, shopID: shopID},
		&UpdateThemePageTool{ctx: ctx, shopID: shopID},
		&UpdateThemeComponentTool{ctx: ctx, shopID: shopID},
		&SuggestPaletteTool{ctx: ctx},
		&GetUploadURLTool{ctx: ctx},
	}
	if shopID != "" {
		// Shop-scoped tools only when we have a shop
		return list
	}
	// Without shop: only create_shop and create_product (no shop_id) are useful; still include update_* for when agent has shop_id in context
	return list
}
