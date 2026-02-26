package tools

import (
	"encoding/json"
	"fmt"

	"encore.app/ai/core"
	"encore.app/shops"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/google/uuid"
)

// CreateShopInput — вход для create_shop. Все поля для ИИ: название, описание, опционально slug.
type CreateShopInput struct {
	Name        string `json:"name" jsonschema_description:"Shop display name"`
	Description string `json:"description" jsonschema_description:"Short description of the shop"`
	Slug        string `json:"slug" jsonschema_description:"URL slug (optional; derived from name if empty)"`
}

// UpdateShopInput — вход для update_shop. shop_id опционален — берётся из контекста сессии, если не передан или невалидный (например "default").
type UpdateShopInput struct {
	ShopID      string  `json:"shop_id,omitempty" jsonschema_description:"ID of the shop to update (optional; use current store from context if omitted)"`
	Name        *string `json:"name,omitempty" jsonschema_description:"New shop name"`
	Description *string `json:"description,omitempty" jsonschema_description:"New description"`
	LogoURL     *string `json:"logo_url,omitempty" jsonschema_description:"URL of the shop logo (use media_id from complete_upload if needed)"`
}

func isValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

func registerShopTools(g *genkit.Genkit) []ai.ToolRef {
	createShop := genkit.DefineTool(g, "create_shop",
		"Creates a new shop. Use when the user wants to create a store. Input: name (required), description, slug (optional).",
		func(tc *ai.ToolContext, in CreateShopInput) (string, error) {
			inputStr, _ := json.Marshal(in)
			core.NotifyToolStart(tc.Context, "create_shop", string(inputStr))
			params := &shops.CreateShopParams{
				Name: in.Name,
				Slug: in.Slug,
			}
			if in.Description != "" {
				params.Description = &in.Description
			}
			resp, err := shops.CreateShop(tc.Context, params)
			if err != nil {
				core.NotifyToolResult(tc.Context, "create_shop", err.Error())
				return "", fmt.Errorf("create shop: %w", err)
			}
			result := fmt.Sprintf("Shop created: id=%s, name=%s, slug=%s", resp.Shop.ID, resp.Shop.Name, resp.Shop.Slug)
			core.NotifyToolResult(tc.Context, "create_shop", result)
			return result, nil
		},
	)
	updateShop := genkit.DefineTool(g, "update_shop",
		"Updates a shop's name, description, or logo. Use shop_id from context (current store); do not pass a placeholder like \"default\". All fields optional except that the current shop is used when shop_id is omitted.",
		func(tc *ai.ToolContext, in UpdateShopInput) (string, error) {
			inputStr, _ := json.Marshal(in)
			core.NotifyToolStart(tc.Context, "update_shop", string(inputStr))
			shopID := in.ShopID
			if shopID == "" || !isValidUUID(shopID) {
				shopID = ShopIDFromContext(tc.Context)
			}
			if shopID == "" || !isValidUUID(shopID) {
				core.NotifyToolResult(tc.Context, "update_shop", "shop_id must be a valid UUID; use the current store from context (do not pass \"default\")")
				return "", fmt.Errorf("shop_id is required and must be a valid UUID (current store context has no valid shop_id)")
			}
			_, err := shops.UpdateShop(tc.Context, shopID, &shops.UpdateShopParams{
				Name:        in.Name,
				Description: in.Description,
				LogoURL:     in.LogoURL,
			})
			if err != nil {
				core.NotifyToolResult(tc.Context, "update_shop", err.Error())
				return "", fmt.Errorf("update shop: %w", err)
			}
			result := "Shop updated successfully."
			core.NotifyToolResult(tc.Context, "update_shop", result)
			return result, nil
		},
	)
	return []ai.ToolRef{createShop, updateShop}
}
