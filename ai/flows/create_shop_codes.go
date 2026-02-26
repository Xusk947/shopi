package flows

// Create-shop stream message codes. Frontend maps these to localized strings.
// No user-facing Russian or other static copy in the flow.
const (
	CodeStatusAnalyzing         = "create_shop.status.analyzing"
	CodeStatusPickingName       = "create_shop.status.picking_name"
	CodeStatusCreatingShop      = "create_shop.status.creating_shop"
	CodeStatusPickingPalette    = "create_shop.status.picking_palette"
	CodeStatusPickingFonts      = "create_shop.status.picking_fonts"
	CodeStatusThemeApplied      = "create_shop.status.theme_applied"
	CodeStatusAddingFirstProduct = "create_shop.status.adding_first_product"
	CodeStatusFirstProductAdded = "create_shop.status.first_product_added"
	CodeDone                    = "create_shop.done"
	CodeErrorCreateShop         = "create_shop.error.create_shop"
	CodeErrorTheme              = "create_shop.error.theme"
	CodeErrorCreateProduct      = "create_shop.error.create_product"
)

// DefaultShopName is the fallback when step returns empty name (API requires a string; frontend can localize display).
const DefaultShopName = "My Shop"
const defaultShopSlug = "my-shop"
