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

	// GenerateStream сам добавляет WithStreaming внутри — свой WithStreaming не передаём,
	// иначе "cannot set stream callback more than once". Чанки прокидываем в цикле ниже.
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
		rlog.Info("LLM response", "agent", agentName)
	}
	return nil
}
