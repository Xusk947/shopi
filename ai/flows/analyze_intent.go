package flows

import (
	"context"
	"encoding/json"
	"strings"

	"encore.app/ai/core"
	"github.com/firebase/genkit/go/ai"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

const analyzeIntentFlowName = "analyze-intent"
const promptNameAnalyzeIntent = "analyze-intent"

// AnalyzeIntentInput -  input for step 1 (query and whether user attached images).
type AnalyzeIntentInput struct {
	Query      string         `json:"query"`
	History    []core.Message `json:"history,omitempty"`
	ImageParts []ImagePart    `json:"image_parts,omitempty"`
	ImageIDs   []string       `json:"image_ids,omitempty"`
}

// analyzeIntentPromptInput -  typed input for the analyze-intent prompt (schema: query, has_images).
type analyzeIntentPromptInput struct {
	Query     string `json:"query"`
	HasImages bool   `json:"has_images"`
}

// AnalyzeIntentFlow -  non-streaming flow: returns structured intent.
type AnalyzeIntentFlow = *gcore.Flow[AnalyzeIntentInput, AnalyzeIntentOutput, struct{}]

// DefineAnalyzeIntentFlow creates the flow: prompt analyze-intent, parse JSON output.
func DefineAnalyzeIntentFlow(g *genkit.Genkit) AnalyzeIntentFlow {
	return genkit.DefineFlow(g, analyzeIntentFlowName,
		func(ctx context.Context, input AnalyzeIntentInput) (AnalyzeIntentOutput, error) {
			prompt := genkit.LookupPrompt(g, promptNameAnalyzeIntent)
			if prompt == nil {
				return AnalyzeIntentOutput{}, nil
			}
			hasImages := len(input.ImageParts) > 0 || len(input.ImageIDs) > 0
			resp, err := prompt.Execute(ctx,
				ai.WithInput(analyzeIntentPromptInput{
					Query:     input.Query,
					HasImages: hasImages,
				}),
				ai.WithConfig(&genai.GenerateContentConfig{MaxOutputTokens: 1024}),
			)
			if err != nil {
				return AnalyzeIntentOutput{}, err
			}
			raw := strings.TrimSpace(resp.Text())
			jsonStr := ExtractJSONObject(raw)
			if jsonStr == "" {
				return AnalyzeIntentOutput{}, nil
			}
			var out AnalyzeIntentOutput
			if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
				return AnalyzeIntentOutput{}, err
			}
			out.Intent.HasAttachedImage = hasImages
			return out, nil
		},
	)
}
