package ai

import (
	"context"

	"encore.app/ai/internal/llm"
	"github.com/tmc/langchaingo/llms"
)

// selectAndCreateLLM selects the best available LLM provider and creates an instance.
// This is an internal helper that wraps llm.SelectAndCreateLLM.
func selectAndCreateLLM(ctx context.Context) (llms.Model, error) {
	return llm.SelectAndCreateLLM(ctx)
}

// selectProvider selects the best available LLM provider (without creating instance).
// This is useful for getting provider info for logging/testing.
func selectProvider(ctx context.Context) (provider, model string, err error) {
	return llm.SelectProvider(ctx)
}

// Provider is the LLM provider name (re-exported from internal/llm for convenience).
const (
	ProviderOpenAI = llm.ProviderOpenAI
	ProviderGemini = llm.ProviderGemini
	ProviderKimi   = llm.ProviderKimi
)

// secretsProvider implements llm.SecretsProvider to provide access to secrets.
type secretsProvider struct{}

func (s *secretsProvider) GetOpenAIAPIKey() string { return secrets.OpenAIAPIKey }
func (s *secretsProvider) GetGoogleAPIKey() string  { return secrets.GoogleAPIKey }
func (s *secretsProvider) GetKimiAPIKey() string   { return secrets.KimiAPIKey }
func (s *secretsProvider) GetKimiBaseURL() string   { return secrets.KimiBaseURL }

var secretsProviderInstance = &secretsProvider{}

func init() {
	// Set the secrets provider during package initialization
	llm.SetSecretsProvider(secretsProviderInstance)
}

// NewLLM creates an LLM for the given provider. Model is optional (provider defaults used if empty).
// For kimi, use OpenAI-compatible endpoint: KimiBaseURL and KimiAPIKey must be set in secrets.
func NewLLM(ctx context.Context, provider, model string) (llms.Model, error) {
	return llm.NewLLM(ctx, provider, model)
}
