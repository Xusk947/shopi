package core

import (
	"context"

	"encore.dev/rlog"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

// RunAgentLLM runs Genkit generate with optional tools and streaming.
func RunAgentLLM(
	ctx context.Context,
	agentName string,
	g *genkit.Genkit,
	systemPrompt string,
	history []Message,
	query string,
	onToken StreamCallback,
	tools []ai.ToolRef,
) error {
	opts := []ai.GenerateOption{
		ai.WithSystem(systemPrompt),
		ai.WithPrompt(query),
		ai.WithConfig(&genai.GenerateContentConfig{
			MaxOutputTokens: int32(MaxTokensAgent),
		}),
	}
	if len(tools) > 0 {
		opts = append(opts, ai.WithTools(tools...))
	}

	// GenerateStream adds WithStreaming internally, so do not pass a custom WithStreaming option here,
	// otherwise you'll get "cannot set stream callback more than once". Forward chunks in the loop below.
	stream := genkit.GenerateStream(ctx, g, opts...)
	var finalResp *ai.ModelResponse
	for v, err := range stream {
		if err != nil {
			return err
		}
		if v == nil {
			continue
		}
		if v.Done && v.Response != nil {
			finalResp = v.Response
			break
		}
		if onToken != nil && v.Chunk != nil {
			if text := v.Chunk.Text(); text != "" {
				_ = onToken(ctx, []byte(text))
			}
		}
	}
	if finalResp != nil {
		rlog.Info("model response", "agent", agentName)
	}
	return nil
}
