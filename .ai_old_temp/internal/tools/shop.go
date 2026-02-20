package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"encore.app/shops"
)

// CreateShopTool creates a new shop.
type CreateShopTool struct {
	Ctx             context.Context
	OnEntityUpdated OnEntityUpdated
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

	resp, err := shops.CreateShop(t.Ctx, &params)
	if err != nil {
		return "", fmt.Errorf("failed to create shop: %v", err)
	}
	if t.OnEntityUpdated != nil {
		t.OnEntityUpdated("shop", resp.Shop.ID)
	}
	return fmt.Sprintf("Shop created successfully: ID=%s, Name=%s, Slug=%s", resp.Shop.ID, resp.Shop.Name, resp.Shop.Slug), nil
}

// UpdateShopTool updates a shop's name, description, or logo.
type UpdateShopTool struct {
	Ctx             context.Context
	ShopID          string
	OnEntityUpdated OnEntityUpdated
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
	_, err := shops.UpdateShop(t.Ctx, t.ShopID, &params)
	if err != nil {
		return "", fmt.Errorf("failed to update shop: %v", err)
	}
	if t.OnEntityUpdated != nil {
		t.OnEntityUpdated("shop", t.ShopID)
	}
	return "Shop updated successfully.", nil
}
