package flows

import (
	"context"
	"strings"

	"encore.app/ai/core"
	"github.com/firebase/genkit/go/ai"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
)

const createShopFlowName = "create-shop"

const promptNameCreateShop = "create-shop"

// CreateShopFlowInput — input for the shop-creation flow (no shop_id yet).
type CreateShopFlowInput struct {
	Query      string         `json:"query"`
	History    []core.Message `json:"history,omitempty"`
	ImageParts []ImagePart    `json:"image_parts,omitempty"`
	ImageIDs   []string       `json:"image_ids,omitempty"`
}

// CreateShopFlowOutput — output (stream goes to sendChunk; shop_id can be set by a tool later).
type CreateShopFlowOutput struct {
	ShopID string `json:"shop_id,omitempty"` // set when create_shop tool is called
}

// CreateShopFlow — streaming flow for the shop creator agent.
type CreateShopFlow = *gcore.Flow[CreateShopFlowInput, CreateShopFlowOutput, string]

// DefineCreateShopFlow creates the streaming flow: create-shop prompt. Tools (e.g. create_shop) can be added later.
func DefineCreateShopFlow(g *genkit.Genkit, tools []ai.ToolRef) CreateShopFlow {
	return genkit.DefineStreamingFlow(g, createShopFlowName,
		func(ctx context.Context, input CreateShopFlowInput, sendChunk gcore.StreamCallback[string]) (CreateShopFlowOutput, error) {
			prompt := genkit.LookupPrompt(g, promptNameCreateShop)
			if prompt == nil {
				return CreateShopFlowOutput{}, nil
			}

			opts := []ai.PromptExecuteOption{
				ai.WithInput(map[string]any{
					"query": input.Query,
					"history": input.History,
				}),
			}
			if len(tools) > 0 {
				opts = append(opts, ai.WithTools(tools...))
			}
			// TODO: add ImageParts to prompt/input when multimodal create-shop is needed

			var streamedText strings.Builder
			stream := prompt.ExecuteStream(ctx, opts...)
			for v, err := range stream {
				if err != nil {
					return CreateShopFlowOutput{}, err
				}
				if v != nil && !v.Done && v.Chunk != nil {
					if text := v.Chunk.Text(); text != "" && sendChunk != nil {
						streamedText.WriteString(text)
						_ = sendChunk(ctx, text)
					}
				}
			}
			return CreateShopFlowOutput{}, nil
		},
	)
}
