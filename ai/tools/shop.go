package tools

import (
	"fmt"

	"encore.app/shops"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// CreateShopInput — вход для create_shop. Все поля для ИИ: название, описание, опционально slug.
type CreateShopInput struct {
	Name        string `json:"name" jsonschema_description:"Shop display name"`
	Description string `json:"description" jsonschema_description:"Short description of the shop"`
	Slug        string `json:"slug" jsonschema_description:"URL slug (optional; derived from name if empty)"`
}

// UpdateShopInput — вход для update_shop. Все поля опциональны.
type UpdateShopInput struct {
	ShopID      string  `json:"shop_id" jsonschema_description:"ID of the shop to update (required)"`
	Name        *string `json:"name,omitempty" jsonschema_description:"New shop name"`
	Description *string `json:"description,omitempty" jsonschema_description:"New description"`
	LogoURL     *string `json:"logo_url,omitempty" jsonschema_description:"URL of the shop logo (use media_id from complete_upload if needed)"`
}

func registerShopTools(g *genkit.Genkit) []ai.ToolRef {
	createShop := genkit.DefineTool(g, "create_shop",
		"Creates a new shop. Use when the user wants to create a store. Input: name (required), description, slug (optional).",
		func(tc *ai.ToolContext, in CreateShopInput) (string, error) {
			params := &shops.CreateShopParams{
				Name: in.Name,
				Slug: in.Slug,
			}
			if in.Description != "" {
				params.Description = &in.Description
			}
			resp, err := shops.CreateShop(tc.Context, params)
			if err != nil {
				return "", fmt.Errorf("create shop: %w", err)
			}
			return fmt.Sprintf("Shop created: id=%s, name=%s, slug=%s", resp.Shop.ID, resp.Shop.Name, resp.Shop.Slug), nil
		},
	)
	updateShop := genkit.DefineTool(g, "update_shop",
		"Updates a shop's name, description, or logo. Requires shop_id. All other fields optional.",
		func(tc *ai.ToolContext, in UpdateShopInput) (string, error) {
			if in.ShopID == "" {
				return "", fmt.Errorf("shop_id is required")
			}
			_, err := shops.UpdateShop(tc.Context, in.ShopID, &shops.UpdateShopParams{
				Name:        in.Name,
				Description: in.Description,
				LogoURL:     in.LogoURL,
			})
			if err != nil {
				return "", fmt.Errorf("update shop: %w", err)
			}
			return "Shop updated successfully.", nil
		},
	)
	return []ai.ToolRef{createShop, updateShop}
}
