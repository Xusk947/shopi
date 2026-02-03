package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"encore.app/products"
	"encore.app/shops"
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

func GetAgentTools(ctx context.Context, shopID string) []tools.Tool {
	return []tools.Tool{
		&CreateShopTool{ctx: ctx},
		&CreateProductTool{ctx: ctx, shopID: shopID},
	}
}
