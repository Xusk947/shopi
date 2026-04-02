package flows

// Create-shop step types: outputs of analyze-intent, shop-name, shop-palette, shop-fonts, first-product.
// Used by the create_shop orchestrator to pass data between steps and to tools.

// AnalyzeIntentOutput -  step 1: structured intent from user message.
type AnalyzeIntentOutput struct {
	Step   string `json:"step"`
	Intent struct {
		Niche            string `json:"niche"`
		Style            string `json:"style"`
		ColorPreferences string `json:"color_preferences"`
		FontPreferences  string `json:"font_preferences"`
		HasFirstProduct  bool   `json:"has_first_product"`
		HasAttachedImage bool   `json:"has_attached_image"`
	} `json:"intent"`
}

// ShopNameOutput -  step 2: proposed shop name and slug.
type ShopNameOutput struct {
	Step string `json:"step"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// ShopPaletteOutput -  step 3: color palette (hex).
type ShopPaletteOutput struct {
	Step    string `json:"step"`
	Palette struct {
		Primary    string `json:"primary"`
		Secondary  string `json:"secondary"`
		Accent     string `json:"accent"`
		Background string `json:"background"`
		Foreground string `json:"foreground"`
	} `json:"palette"`
}

// ShopFontsOutput -  step 4: heading and body fonts.
type ShopFontsOutput struct {
	Step  string `json:"step"`
	Fonts struct {
		Heading string `json:"heading"`
		Body    string `json:"body"`
	} `json:"fonts"`
}

// FirstProductOutput -  step 5: whether to create first product and its data.
type FirstProductOutput struct {
	Step         string `json:"step"`
	FirstProduct struct {
		Create           bool     `json:"create"`
		Title            string   `json:"title,omitempty"`
		Description      string   `json:"description,omitempty"`
		UseAttachedImage bool     `json:"use_attached_image,omitempty"`
		ProductType      string   `json:"product_type,omitempty"`
		Vendor           string   `json:"vendor,omitempty"`
		Price            *float64 `json:"price,omitempty"` // default variant price so product is sellable
	} `json:"first_product"`
}
