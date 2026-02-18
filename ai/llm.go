package ai

import (
	"context"
	"errors"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/googleai"
	"github.com/tmc/langchaingo/llms/openai"
)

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
	switch provider {
	case ProviderGemini:
		if secrets.GoogleAPIKey == "" {
			return nil, errMissingSecret("GoogleAPIKey (for gemini)")
		}
		opts := []googleai.Option{googleai.WithAPIKey(secrets.GoogleAPIKey)}
		m := model
		if m == "" {
			m = "gemini-2.5-flash" // default: good balance of speed and context
		}
		opts = append(opts, googleai.WithDefaultModel(m))
		return googleai.New(ctx, opts...)
	case ProviderKimi:
		if secrets.KimiAPIKey == "" || secrets.KimiBaseURL == "" {
			return nil, errMissingSecret("KimiAPIKey and KimiBaseURL (for kimi)")
		}
		opts := []openai.Option{
			openai.WithToken(secrets.KimiAPIKey),
			openai.WithBaseURL(secrets.KimiBaseURL),
		}
		if model != "" {
			opts = append(opts, openai.WithModel(model))
		} else {
			opts = append(opts, openai.WithModel("kimi-k2.5"))
		}
		return openai.New(opts...)
	case ProviderOpenAI:
		fallthrough
	default:
		if secrets.OpenAIAPIKey == "" {
			return nil, errMissingSecret("OpenAIAPIKey (for openai)")
		}
		opts := []openai.Option{openai.WithToken(secrets.OpenAIAPIKey)}
		if model != "" {
			opts = append(opts, openai.WithModel(model))
		}
		return openai.New(opts...)
	}
}
