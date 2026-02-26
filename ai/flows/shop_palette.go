package flows

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/firebase/genkit/go/ai"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

const shopPaletteFlowName = "shop-palette"
const promptNameShopPalette = "shop-palette"

// ShopPaletteInput — input for step 3 (intent + shop name).
type ShopPaletteInput struct {
	Query    string               `json:"query"`
	Intent   AnalyzeIntentOutput  `json:"intent"`
	ShopName string               `json:"shop_name"`
}

// shopPalettePromptInput — typed input for the shop-palette prompt (schema: query, intent_niche, intent_style, color_preferences, shop_name).
type shopPalettePromptInput struct {
	Query             string `json:"query"`
	IntentNiche       string `json:"intent_niche"`
	IntentStyle       string `json:"intent_style"`
	ColorPreferences  string `json:"color_preferences"`
	ShopName          string `json:"shop_name"`
}

// ShopPaletteFlow — non-streaming flow: returns palette.
type ShopPaletteFlow = *gcore.Flow[ShopPaletteInput, ShopPaletteOutput, struct{}]

// DefineShopPaletteFlow creates the flow: prompt shop-palette, parse JSON output.
func DefineShopPaletteFlow(g *genkit.Genkit) ShopPaletteFlow {
	return genkit.DefineFlow(g, shopPaletteFlowName,
		func(ctx context.Context, input ShopPaletteInput) (ShopPaletteOutput, error) {
			prompt := genkit.LookupPrompt(g, promptNameShopPalette)
			if prompt == nil {
				return ShopPaletteOutput{}, nil
			}
			resp, err := prompt.Execute(ctx,
				ai.WithInput(shopPalettePromptInput{
					Query:            input.Query,
					IntentNiche:      input.Intent.Intent.Niche,
					IntentStyle:      input.Intent.Intent.Style,
					ColorPreferences: input.Intent.Intent.ColorPreferences,
					ShopName:         input.ShopName,
				}),
				ai.WithConfig(&genai.GenerateContentConfig{MaxOutputTokens: 512}),
			)
			if err != nil {
				return ShopPaletteOutput{}, err
			}
			jsonStr := extractJSONObject(strings.TrimSpace(resp.Text()))
			if jsonStr == "" {
				return ShopPaletteOutput{}, nil
			}
			var out ShopPaletteOutput
			if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
				return ShopPaletteOutput{}, err
			}
			return out, nil
		},
	)
}
