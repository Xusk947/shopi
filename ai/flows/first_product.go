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

const firstProductFlowName = "first-product"
const promptNameFirstProduct = "first-product"

// FirstProductInput — input for step 5 (intent + shop name + whether user has images).
type FirstProductInput struct {
	Query             string               `json:"query"`
	Intent            AnalyzeIntentOutput  `json:"intent"`
	ShopName          string               `json:"shop_name"`
	HasAttachedImage  bool                 `json:"has_attached_image"`
}

// firstProductPromptInput — typed input for the first-product prompt (schema: query, intent_has_first_product, has_attached_image, shop_name).
type firstProductPromptInput struct {
	Query                   string `json:"query"`
	IntentHasFirstProduct   bool   `json:"intent_has_first_product"`
	HasAttachedImage        bool   `json:"has_attached_image"`
	ShopName                string `json:"shop_name"`
}

// FirstProductFlow — non-streaming flow: returns first product decision and data.
type FirstProductFlow = *gcore.Flow[FirstProductInput, FirstProductOutput, struct{}]

// DefineFirstProductFlow creates the flow: prompt first-product, parse JSON output.
func DefineFirstProductFlow(g *genkit.Genkit) FirstProductFlow {
	return genkit.DefineFlow(g, firstProductFlowName,
		func(ctx context.Context, input FirstProductInput) (FirstProductOutput, error) {
			prompt := genkit.LookupPrompt(g, promptNameFirstProduct)
			if prompt == nil {
				return FirstProductOutput{}, nil
			}
			resp, err := prompt.Execute(ctx,
				ai.WithInput(firstProductPromptInput{
					Query:                 input.Query,
					IntentHasFirstProduct: input.Intent.Intent.HasFirstProduct,
					HasAttachedImage:      input.HasAttachedImage,
					ShopName:              input.ShopName,
				}),
				ai.WithConfig(&genai.GenerateContentConfig{MaxOutputTokens: 1024}),
			)
			if err != nil {
				return FirstProductOutput{}, err
			}
			jsonStr := extractJSONObject(strings.TrimSpace(resp.Text()))
			if jsonStr == "" {
				return FirstProductOutput{}, nil
			}
			var out FirstProductOutput
			if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
				return FirstProductOutput{}, err
			}
			return out, nil
		},
	)
}
