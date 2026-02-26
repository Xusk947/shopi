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

const shopFontsFlowName = "shop-fonts"
const promptNameShopFonts = "shop-fonts"

// ShopFontsInput — input for step 4 (intent + shop name).
type ShopFontsInput struct {
	Query    string              `json:"query"`
	Intent   AnalyzeIntentOutput `json:"intent"`
	ShopName string              `json:"shop_name"`
}

// shopFontsPromptInput — typed input for the shop-fonts prompt (schema: query, intent_style, font_preferences, shop_name).
type shopFontsPromptInput struct {
	Query            string `json:"query"`
	IntentStyle      string `json:"intent_style"`
	FontPreferences  string `json:"font_preferences"`
	ShopName         string `json:"shop_name"`
}

// ShopFontsFlow — non-streaming flow: returns fonts.
type ShopFontsFlow = *gcore.Flow[ShopFontsInput, ShopFontsOutput, struct{}]

// DefineShopFontsFlow creates the flow: prompt shop-fonts, parse JSON output.
func DefineShopFontsFlow(g *genkit.Genkit) ShopFontsFlow {
	return genkit.DefineFlow(g, shopFontsFlowName,
		func(ctx context.Context, input ShopFontsInput) (ShopFontsOutput, error) {
			prompt := genkit.LookupPrompt(g, promptNameShopFonts)
			if prompt == nil {
				return ShopFontsOutput{}, nil
			}
			resp, err := prompt.Execute(ctx,
				ai.WithInput(shopFontsPromptInput{
					Query:           input.Query,
					IntentStyle:     input.Intent.Intent.Style,
					FontPreferences: input.Intent.Intent.FontPreferences,
					ShopName:        input.ShopName,
				}),
				ai.WithConfig(&genai.GenerateContentConfig{MaxOutputTokens: 512}),
			)
			if err != nil {
				return ShopFontsOutput{}, err
			}
			jsonStr := extractJSONObject(strings.TrimSpace(resp.Text()))
			if jsonStr == "" {
				return ShopFontsOutput{}, nil
			}
			var out ShopFontsOutput
			if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
				return ShopFontsOutput{}, err
			}
			return out, nil
		},
	)
}
