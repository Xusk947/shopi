package ai

import (
	"context"

	agenttools "encore.app/ai/internal/tools"
	"github.com/tmc/langchaingo/tools"
)

// OnEntityUpdated is an alias for agenttools.OnEntityUpdated to maintain backward compatibility.
// Deprecated: Use agenttools.OnEntityUpdated directly.
type OnEntityUpdated = agenttools.OnEntityUpdated

func GetAgentTools(ctx context.Context, shopID string, onEntityUpdated agenttools.OnEntityUpdated) []tools.Tool {
	list := []tools.Tool{
		&agenttools.CreateShopTool{Ctx: ctx, OnEntityUpdated: onEntityUpdated},
		&agenttools.CreateProductTool{Ctx: ctx, ShopID: shopID, OnEntityUpdated: onEntityUpdated},
		&agenttools.UpdateShopTool{Ctx: ctx, ShopID: shopID, OnEntityUpdated: onEntityUpdated},
		&agenttools.UpdateProductTool{Ctx: ctx, OnEntityUpdated: onEntityUpdated},
		&agenttools.CreateProductOptionTool{Ctx: ctx},
		&agenttools.CreateProductVariantTool{Ctx: ctx},
		&agenttools.UpdateProductVariantTool{Ctx: ctx},
		&agenttools.UpdateThemeTool{Ctx: ctx, ShopID: shopID, OnEntityUpdated: onEntityUpdated},
		&agenttools.UpdateThemePageTool{Ctx: ctx, ShopID: shopID},
		&agenttools.UpdateThemeComponentTool{Ctx: ctx, ShopID: shopID},
		&agenttools.SuggestPaletteTool{Ctx: ctx},
		&agenttools.GetUploadURLTool{Ctx: ctx},
	}
	if shopID != "" {
		// Shop-scoped tools only when we have a shop
		return list
	}
	// Without shop: only create_shop and create_product (no shop_id) are useful; still include update_* for when agent has shop_id in context
	return list
}
