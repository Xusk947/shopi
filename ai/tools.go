package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"encore.app/products"
	"encore.app/shops"
	"encore.app/themes"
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

// UpdateThemeTool updates the shop's theme colors.
type UpdateThemeTool struct {
	ctx    context.Context
	shopID string
}

func (t *UpdateThemeTool) Name() string {
	return "update_theme_colors"
}

func (t *UpdateThemeTool) Description() string {
	return "Updates the shop's theme colors. Input should be a JSON string with 'primary', 'secondary', 'accent', 'background', 'foreground'."
}

func (t *UpdateThemeTool) Call(ctx context.Context, input string) (string, error) {
	var colors map[string]string
	if err := json.Unmarshal([]byte(input), &colors); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}

	// Get current theme to preserve other settings
	// Note: We're calling the API directly via the package function
	themeData, err := themes.GetOrCreateShopTheme(t.ctx, t.shopID)
	if err != nil {
		return "", fmt.Errorf("failed to get shop theme: %v", err)
	}

	var currentColors map[string]interface{}
	if err := json.Unmarshal(themeData.Globals.Colors, &currentColors); err != nil {
		currentColors = make(map[string]interface{})
	}

	// Merge new colors
	for k, v := range colors {
		currentColors[k] = v
	}

	newColorsJSON, _ := json.Marshal(currentColors)
	newColorsRaw := json.RawMessage(newColorsJSON)

	_, err = themes.UpdateActiveThemeGlobals(t.ctx, t.shopID, &themes.UpdateThemeGlobalsParams{
		Colors:      &newColorsRaw,
		Typography:  &themeData.Globals.Typography,
		Spacing:     &themeData.Globals.Spacing,
		Borders:     &themeData.Globals.Borders,
		Shadows:     &themeData.Globals.Shadows,
		OtherStyles: &themeData.Globals.OtherStyles,
	})
	if err != nil {
		return "", fmt.Errorf("failed to update theme: %v", err)
	}

	return "Theme colors updated successfully", nil
}

// UpdateComponentTemplateTool updates a specific component's JSON template.
type UpdateComponentTemplateTool struct {
	ctx     context.Context
	themeID string
}

func (t *UpdateComponentTemplateTool) Name() string {
	return "update_component_template"
}

func (t *UpdateComponentTemplateTool) Description() string {
	return "Updates a component's JSON template. Input should be a JSON string with 'component_id' and 'template' (the new JSON template object)."
}

func (t *UpdateComponentTemplateTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		ComponentID string          `json:"component_id"`
		Template    json.RawMessage `json:"template"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}

	_, err := themes.UpdateComponent(t.ctx, t.themeID, params.ComponentID, &themes.UpdateComponentParams{
		Template: &params.Template,
	})
	if err != nil {
		return "", fmt.Errorf("failed to update component template: %v", err)
	}

	return "Component template updated successfully", nil
}

// CreatePageTool creates a new page with a route.
type CreatePageTool struct {
	ctx     context.Context
	themeID string
}

func (t *CreatePageTool) Name() string {
	return "create_page"
}

func (t *CreatePageTool) Description() string {
	return "Creates a new page with a route (e.g., '/', '/products', '/products/[id]'). Input should be a JSON string with 'route', 'title', 'description', 'is_dynamic' (boolean for dynamic routes like /products/[id]), and optional 'layout_config' and 'seo_config'."
}

func (t *CreatePageTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		Route        string          `json:"route"`
		Title        string          `json:"title"`
		Description  string          `json:"description"`
		IsDynamic    bool            `json:"is_dynamic"`
		LayoutConfig json.RawMessage `json:"layout_config,omitempty"`
		SEOConfig    json.RawMessage `json:"seo_config,omitempty"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}

	createParams := &themes.CreatePageParams{
		ThemeID:     t.themeID,
		Route:       params.Route,
		Title:       params.Title,
		Description: &params.Description,
		IsDynamic:   params.IsDynamic,
		SortOrder:   0,
	}

	if len(params.LayoutConfig) > 0 {
		createParams.LayoutConfig = &params.LayoutConfig
	}
	if len(params.SEOConfig) > 0 {
		createParams.SEOConfig = &params.SEOConfig
	}

	page, err := themes.CreatePage(t.ctx, t.themeID, createParams)
	if err != nil {
		return "", fmt.Errorf("failed to create page: %v", err)
	}

	return fmt.Sprintf("Page created successfully with ID: %s, Route: %s", page.ID, page.Route), nil
}

// AddComponentToPageTool adds a component to a page section.
type AddComponentToPageTool struct {
	ctx context.Context
}

func (t *AddComponentToPageTool) Name() string {
	return "add_component_to_page"
}

func (t *AddComponentToPageTool) Description() string {
	return "Adds a component to a page section. Input should be a JSON string with 'page_id', 'component_id', 'section' (e.g., 'hero', 'main', 'footer'), 'sort_order', and optional 'props' (component properties as JSON)."
}

func (t *AddComponentToPageTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		PageID      string          `json:"page_id"`
		ComponentID string          `json:"component_id"`
		Section     string          `json:"section"`
		SortOrder   int             `json:"sort_order"`
		Props       json.RawMessage `json:"props,omitempty"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}

	addParams := &themes.AddComponentToPageParams{
		PageID:      params.PageID,
		ComponentID: params.ComponentID,
		Section:     params.Section,
		SortOrder:   params.SortOrder,
	}

	if len(params.Props) > 0 {
		addParams.Props = &params.Props
	}

	pc, err := themes.AddComponentToPage(t.ctx, params.PageID, addParams)
	if err != nil {
		return "", fmt.Errorf("failed to add component to page: %v", err)
	}

	return fmt.Sprintf("Component added to page successfully. PageComponent ID: %s", pc.ID), nil
}

func GetAgentTools(ctx context.Context, shopID string) []tools.Tool {
	// Try to get theme ID for the shop
	var themeID string
	themeData, err := themes.GetOrCreateShopTheme(ctx, shopID)
	if err == nil {
		themeID = themeData.Theme.ID
	}

	return []tools.Tool{
		&CreateShopTool{ctx: ctx},
		&CreateProductTool{ctx: ctx, shopID: shopID},
		&UpdateThemeTool{ctx: ctx, shopID: shopID},
		&UpdateComponentTemplateTool{ctx: ctx, themeID: themeID},
		&CreatePageTool{ctx: ctx, themeID: themeID},
		&AddComponentToPageTool{ctx: ctx},
	}
}
