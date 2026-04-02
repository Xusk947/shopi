package flows

import (
	"context"
	"fmt"
	"strings"

	"encore.app/ai/core"
	"encore.app/ai/tools"
	"encore.app/products"
	"encore.app/shops"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
)

const createShopFlowName = "create-shop"

// CreateShopFlowInput -  input for the shop-creation flow (no shop_id yet).
type CreateShopFlowInput struct {
	Query      string         `json:"query"`
	History    []core.Message `json:"history,omitempty"`
	ImageParts []ImagePart    `json:"image_parts,omitempty"`
	ImageIDs   []string       `json:"image_ids,omitempty"`
}

// CreateShopFlowOutput -  output: shop_id and name after creation; stream sends status codes (create_shop.*).
type CreateShopFlowOutput struct {
	ShopID string `json:"shop_id,omitempty"`
	Name   string `json:"name,omitempty"` // for frontend interpolation when showing CodeDone
}

// CreateShopFlow -  streaming flow: orchestrates analyze-intent → shop-name → create_shop → palette → fonts → first-product → theme-edit → create_product.
type CreateShopFlow = *gcore.Flow[CreateShopFlowInput, CreateShopFlowOutput, string]

// CreateShopDeps -  dependencies for the create-shop orchestrator (step flows).
type CreateShopDeps struct {
	G             *genkit.Genkit
	AnalyzeIntent AnalyzeIntentFlow
	ShopName      ShopNameFlow
	ShopPalette   ShopPaletteFlow
	ShopFonts     ShopFontsFlow
	FirstProduct  FirstProductFlow
}

// DefineCreateShopFlow creates the streaming flow that runs step flows in order, calls shops/products APIs, and streams status.
func DefineCreateShopFlow(deps CreateShopDeps) CreateShopFlow {
	return genkit.DefineStreamingFlow(deps.G, createShopFlowName,
		func(ctx context.Context, input CreateShopFlowInput, sendChunk gcore.StreamCallback[string]) (CreateShopFlowOutput, error) {
			send := func(code string) {
				if sendChunk != nil && code != "" {
					_ = sendChunk(ctx, code+"\n\n")
				}
			}

			// Step 1: analyze-intent
			send(CodeStatusAnalyzing)
			var intent AnalyzeIntentOutput
			for r, err := range deps.AnalyzeIntent.Stream(ctx, AnalyzeIntentInput{
				Query: input.Query, ImageParts: input.ImageParts, ImageIDs: input.ImageIDs,
			}) {
				if err != nil {
					return CreateShopFlowOutput{}, err
				}
				if r != nil && r.Done {
					intent = r.Output
					break
				}
			}

			// Step 2: shop-name
			send(CodeStatusPickingName)
			var nameOut ShopNameOutput
			for r, err := range deps.ShopName.Stream(ctx, ShopNameInput{Query: input.Query, Intent: intent}) {
				if err != nil {
					return CreateShopFlowOutput{}, err
				}
				if r != nil && r.Done {
					nameOut = r.Output
					break
				}
			}
			if nameOut.Name == "" {
				nameOut.Name = DefaultShopName
				nameOut.Slug = defaultShopSlug
			}
			if nameOut.Slug == "" {
				nameOut.Slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(nameOut.Name), " ", "-"))
			}
			send(CodeStatusPickingName + `|{"shopName":"` + nameOut.Name + `"}`)

			// Create shop via Encore API
			send(CodeStatusCreatingShop)
			shopResp, err := shops.CreateShop(ctx, &shops.CreateShopParams{
				Name: nameOut.Name,
				Slug: nameOut.Slug,
			})
			if err != nil {
				send(CodeErrorCreateShop)
				return CreateShopFlowOutput{}, err
			}
			shopID := shopResp.Shop.ID
			ctx = tools.WithShopID(ctx, shopID)

			// Step 3: shop-palette
			send(CodeStatusPickingPalette)
			var paletteOut ShopPaletteOutput
			for r, err := range deps.ShopPalette.Stream(ctx, ShopPaletteInput{
				Query: input.Query, Intent: intent, ShopName: nameOut.Name,
			}) {
				if err != nil {
					return CreateShopFlowOutput{ShopID: shopID, Name: nameOut.Name}, err
				}
				if r != nil && r.Done {
					paletteOut = r.Output
					break
				}
			}

			// Send palette details
			if paletteOut.Palette.Primary != "" {
				colors := []string{}
				if paletteOut.Palette.Primary != "" {
					colors = append(colors, `"`+paletteOut.Palette.Primary+`"`)
				}
				if paletteOut.Palette.Background != "" {
					colors = append(colors, `"`+paletteOut.Palette.Background+`"`)
				}
				if paletteOut.Palette.Accent != "" {
					colors = append(colors, `"`+paletteOut.Palette.Accent+`"`)
				}
				if paletteOut.Palette.Foreground != "" {
					colors = append(colors, `"`+paletteOut.Palette.Foreground+`"`)
				}
				if paletteOut.Palette.Secondary != "" {
					colors = append(colors, `"`+paletteOut.Palette.Secondary+`"`)
				}
				send(CodeStatusPickingPalette + `|{"palette":[` + strings.Join(colors, ",") + `]}`)
			}

			// Step 4: shop-fonts
			send(CodeStatusPickingFonts)
			var fontsOut ShopFontsOutput
			for r, err := range deps.ShopFonts.Stream(ctx, ShopFontsInput{
				Query: input.Query, Intent: intent, ShopName: nameOut.Name,
			}) {
				if err != nil {
					return CreateShopFlowOutput{ShopID: shopID, Name: nameOut.Name}, err
				}
				if r != nil && r.Done {
					fontsOut = r.Output
					break
				}
			}
			// Defaults: avoid "Inter Inter" -  use distinct heading vs body when missing or same
			if fontsOut.Fonts.Heading == "" {
				fontsOut.Fonts.Heading = "Poppins"
			}
			if fontsOut.Fonts.Body == "" {
				fontsOut.Fonts.Body = "Inter"
			}
			if fontsOut.Fonts.Heading == fontsOut.Fonts.Body {
				// Same font for both: keep body, pick a different heading
				if fontsOut.Fonts.Body == "Inter" {
					fontsOut.Fonts.Heading = "Poppins"
				} else {
					fontsOut.Fonts.Heading = "Montserrat"
				}
			}
			send(CodeStatusPickingFonts + `|{"fonts":{"heading":"` + fontsOut.Fonts.Heading + `","body":"` + fontsOut.Fonts.Body + `"}}`)

			// theme-edit: apply palette + fonts
			if paletteOut.Palette.Primary != "" || paletteOut.Palette.Background != "" || fontsOut.Fonts.Heading != "" {
				themeParams := &shops.UpdateThemeParams{}
				if paletteOut.Palette.Primary != "" {
					themeParams.PrimaryColor = &paletteOut.Palette.Primary
				}
				if paletteOut.Palette.Background != "" {
					themeParams.BackgroundColor = &paletteOut.Palette.Background
				}
				if paletteOut.Palette.Accent != "" {
					themeParams.AccentColor = &paletteOut.Palette.Accent
				}
				if paletteOut.Palette.Foreground != "" {
					themeParams.TextColor = &paletteOut.Palette.Foreground
				}
				if paletteOut.Palette.Secondary != "" {
					themeParams.TextMutedColor = &paletteOut.Palette.Secondary
				}
				if fontsOut.Fonts.Heading != "" {
					themeParams.FontHeading = &fontsOut.Fonts.Heading
				}
				if fontsOut.Fonts.Body != "" {
					themeParams.FontBody = &fontsOut.Fonts.Body
				}
				_, err = shops.UpdateTheme(ctx, shopID, themeParams)
				if err != nil {
					send(CodeErrorTheme)
				} else {
					send(CodeStatusThemeApplied)
				}
			}

			// Step 5: first-product
			var firstOut FirstProductOutput
			for r, err := range deps.FirstProduct.Stream(ctx, FirstProductInput{
				Query: input.Query, Intent: intent, ShopName: nameOut.Name,
				HasAttachedImage: intent.Intent.HasAttachedImage,
			}) {
				if err != nil {
					return CreateShopFlowOutput{ShopID: shopID, Name: nameOut.Name}, err
				}
				if r != nil && r.Done {
					firstOut = r.Output
					break
				}
			}

			if firstOut.FirstProduct.Create && firstOut.FirstProduct.Title != "" {
				send(CodeStatusAddingFirstProduct)
				statusActive := products.StatusActive
				params := &products.CreateProductParams{
					ShopID: shopID,
					Title:  firstOut.FirstProduct.Title,
					Status: &statusActive, // first product visible in store immediately
				}
				if firstOut.FirstProduct.Description != "" {
					params.Description = &firstOut.FirstProduct.Description
				}
				if firstOut.FirstProduct.UseAttachedImage && len(input.ImageIDs) > 0 {
					params.ImageIDs = input.ImageIDs
				}
				if firstOut.FirstProduct.ProductType != "" {
					params.ProductType = &firstOut.FirstProduct.ProductType
				}
				if firstOut.FirstProduct.Vendor != "" {
					params.Vendor = &firstOut.FirstProduct.Vendor
				}
				resp, err := products.CreateProduct(ctx, params)
				if err != nil {
					send(CodeErrorCreateProduct)
				} else {
					// Create default variant with price so the product is sellable
					priceStr := ""
					if firstOut.FirstProduct.Price != nil && resp != nil && resp.Product != nil {
						_, _ = products.CreateVariant(ctx, resp.Product.ID, &products.CreateVariantParams{
							ProductID: resp.Product.ID,
							Title:     "Default",
							Price:     firstOut.FirstProduct.Price,
						})
						priceStr = fmt.Sprintf("%.2f", *firstOut.FirstProduct.Price)
					}

					// Send product detail
					imgUrl := ""
					if len(params.ImageIDs) > 0 {
						imgUrl = "/cdn/" + params.ImageIDs[0]
					}

					// Escape title for JSON
					escapedTitle := strings.ReplaceAll(firstOut.FirstProduct.Title, `"`, `\"`)
					send(CodeStatusFirstProductAdded + `|{"product":{"title":"` + escapedTitle + `","price":"` + priceStr + `","imageUrl":"` + imgUrl + `"}}`)
				}
			}

			send(CodeDone)
			return CreateShopFlowOutput{ShopID: shopID, Name: nameOut.Name}, nil
		},
	)
}
