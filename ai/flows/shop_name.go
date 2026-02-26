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

const shopNameFlowName = "shop-name"
const promptNameShopName = "shop-name"

// ShopNameInput — input for step 2 (query + intent from step 1).
type ShopNameInput struct {
	Query  string               `json:"query"`
	Intent AnalyzeIntentOutput   `json:"intent"`
}

// shopNamePromptInput — typed input for the shop-name prompt (schema: query, intent_niche, intent_style).
type shopNamePromptInput struct {
	Query       string `json:"query"`
	IntentNiche string `json:"intent_niche"`
	IntentStyle string `json:"intent_style"`
}

// ShopNameFlow — non-streaming flow: returns name and slug.
type ShopNameFlow = *gcore.Flow[ShopNameInput, ShopNameOutput, struct{}]

// DefineShopNameFlow creates the flow: prompt shop-name, parse JSON output.
func DefineShopNameFlow(g *genkit.Genkit) ShopNameFlow {
	return genkit.DefineFlow(g, shopNameFlowName,
		func(ctx context.Context, input ShopNameInput) (ShopNameOutput, error) {
			prompt := genkit.LookupPrompt(g, promptNameShopName)
			if prompt == nil {
				return ShopNameOutput{}, nil
			}
			resp, err := prompt.Execute(ctx,
				ai.WithInput(shopNamePromptInput{
					Query:       input.Query,
					IntentNiche: input.Intent.Intent.Niche,
					IntentStyle: input.Intent.Intent.Style,
				}),
				ai.WithConfig(&genai.GenerateContentConfig{MaxOutputTokens: 512}),
			)
			if err != nil {
				return ShopNameOutput{}, err
			}
			jsonStr := extractJSONObject(strings.TrimSpace(resp.Text()))
			if jsonStr == "" {
				return ShopNameOutput{}, nil
			}
			var out ShopNameOutput
			if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
				return ShopNameOutput{}, err
			}
			return out, nil
		},
	)
}
