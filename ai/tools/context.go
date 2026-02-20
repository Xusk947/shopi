package tools

import "context"

type ctxKey string

const shopIDKey ctxKey = "shop_id"

// WithShopID returns a context with shop_id set. Use in the request path so tools can read it.
func WithShopID(ctx context.Context, shopID string) context.Context {
	if shopID == "" {
		return ctx
	}
	return context.WithValue(ctx, shopIDKey, shopID)
}

// ShopIDFromContext returns the shop_id from context, or empty string if not set.
func ShopIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(shopIDKey).(string)
	return v
}
