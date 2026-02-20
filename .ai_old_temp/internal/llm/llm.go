package llm

import (
	"context"
	"errors"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/googleai"
	"github.com/tmc/langchaingo/llms/openai"
)

// SecretsProvider provides access to LLM API keys.
// This interface breaks the circular dependency by allowing tools to use LLM functions
// without importing the main ai package.
type SecretsProvider interface {
	GetOpenAIAPIKey() string
	GetGoogleAPIKey() string
	GetKimiAPIKey() string
	GetKimiBaseURL() string
}

var defaultSecrets SecretsProvider

// SetSecretsProvider sets the secrets provider for LLM functions.
// This should be called during service initialization.
func SetSecretsProvider(provider SecretsProvider) {
	defaultSecrets = provider
}

func errMissingSecret(msg string) error {
	return errors.New("missing secret: " + msg)
}

// Provider is the LLM provider name.
const (
	ProviderOpenAI = "openai"
	ProviderGemini = "gemini"
	ProviderKimi   = "kimi"
)

// NewLLM creates an LLM for the given provider. Model is optional (provider defaults used if empty).
// For kimi, use OpenAI-compatible endpoint: KimiBaseURL and KimiAPIKey must be set in secrets.
func NewLLM(ctx context.Context, provider, model string) (llms.Model, error) {
	if defaultSecrets == nil {
		return nil, errors.New("secrets provider not set, call llm.SetSecretsProvider during initialization")
	}

	switch provider {
	case ProviderGemini:
		apiKey := defaultSecrets.GetGoogleAPIKey()
		if apiKey == "" {
			return nil, errMissingSecret("GoogleAPIKey (for gemini)")
		}
		opts := []googleai.Option{googleai.WithAPIKey(apiKey)}
		m := model
		if m == "" {
			m = "gemini-2.5-flash" // default: good balance of speed and context
		}
		opts = append(opts, googleai.WithDefaultModel(m))
		return googleai.New(ctx, opts...)
	case ProviderKimi:
		apiKey := defaultSecrets.GetKimiAPIKey()
		baseURL := defaultSecrets.GetKimiBaseURL()
		if apiKey == "" || baseURL == "" {
			return nil, errMissingSecret("KimiAPIKey and KimiBaseURL (for kimi)")
		}
		opts := []openai.Option{
			openai.WithToken(apiKey),
			openai.WithBaseURL(baseURL),
		}
		if model != "" {
			opts = append(opts, openai.WithModel(model))
		} else {
			opts = append(opts, openai.WithModel("kimi-k2.5"))
		}
		return openai.New(opts...)
	case ProviderOpenAI:
		apiKey := defaultSecrets.GetOpenAIAPIKey()
		if apiKey == "" {
			return nil, errMissingSecret("OpenAIAPIKey (for openai)")
		}
		opts := []openai.Option{openai.WithToken(apiKey)}
		if model != "" {
			opts = append(opts, openai.WithModel(model))
		}
		return openai.New(opts...)
	default:
		apiKey := defaultSecrets.GetOpenAIAPIKey()
		if apiKey == "" {
			return nil, errMissingSecret("OpenAIAPIKey (for openai)")
		}
		opts := []openai.Option{openai.WithToken(apiKey)}
		if model != "" {
			opts = append(opts, openai.WithModel(model))
		}
		return openai.New(opts...)
	}
}
