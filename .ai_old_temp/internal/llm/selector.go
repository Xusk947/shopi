package llm

import (
	"context"
	"errors"

	"github.com/tmc/langchaingo/llms"
)

// SelectProvider chooses the best available LLM provider based on configured secrets.
// Priority: Gemini > OpenAI > Kimi
// Returns (provider, model, error)
func SelectProvider(ctx context.Context) (string, string, error) {
	if defaultSecrets == nil {
		return "", "", errors.New("secrets provider not set")
	}

	// Priority 1: Gemini (best balance of speed and context)
	if defaultSecrets.GetGoogleAPIKey() != "" {
		return ProviderGemini, "gemini-3-flash-preview", nil
	}

	// Priority 2: OpenAI
	if defaultSecrets.GetOpenAIAPIKey() != "" {
		return ProviderOpenAI, "", nil // Use default model
	}

	// Priority 3: Kimi
	if defaultSecrets.GetKimiAPIKey() != "" && defaultSecrets.GetKimiBaseURL() != "" {
		return ProviderKimi, "kimi-k2.5", nil
	}

	return "", "", errors.New("no LLM provider available: no API keys configured")
}

// SelectAndCreateLLM selects the best available provider and creates an LLM instance.
func SelectAndCreateLLM(ctx context.Context) (llms.Model, error) {
	provider, model, err := SelectProvider(ctx)
	if err != nil {
		return nil, err
	}
	return NewLLM(ctx, provider, model)
}
