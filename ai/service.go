package ai

import (
	"context"
	"fmt"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/openai"
)

var secrets struct {
	OpenAIAPIKey string
}

//encore:service
type Service struct {
}

func initService() (*Service, error) {
	return &Service{}, nil
}

type AgentParams struct {
	Prompt   string   `json:"prompt"`
	ShopID   string   `json:"shop_id,omitempty"` // Optional, if already in a shop context
	ImageIDs []string `json:"image_ids,omitempty"`
}

type AgentResponse struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

// Agent handles AI-driven shop management and creation.
//
//encore:api auth method=POST path=/ai/agent
func (s *Service) Agent(ctx context.Context, params *AgentParams) (*AgentResponse, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	if secrets.OpenAIAPIKey == "" {
		return nil, &errs.Error{Code: errs.Internal, Message: "OpenAI API Key not configured"}
	}

	llm, err := openai.New(openai.WithToken(secrets.OpenAIAPIKey))
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to initialize LLM")
	}

	agentTools := GetAgentTools(ctx, params.ShopID)
	agent := agents.NewOneShotAgent(llm, agentTools, agents.WithMaxIterations(5))
	executor := agents.NewExecutor(agent)

	// Build the prompt context with design system knowledge
	systemPrompt := `You are an expert shop management and design system assistant. You can:
- Create shops and products
- Create pages with routes (static like "/about" or dynamic like "/products/[id]")
- Update theme colors and styles
- Create and configure components with proper templates
- Add components to page sections with appropriate layouts

` + DesignSystemKnowledge + `

Current Context:`
	if params.ShopID != "" {
		systemPrompt += fmt.Sprintf("\n- Shop ID: %s", params.ShopID)
	}
	if len(params.ImageIDs) > 0 {
		systemPrompt += fmt.Sprintf("\n- Available images (%d): %v", len(params.ImageIDs), params.ImageIDs)
	}
	systemPrompt += "\n\nWhen creating pages and components, follow the design system guidelines above. Use proper component templates, layout patterns, and design tokens."

	fullPrompt := fmt.Sprintf("%s\n\nUser request: %s", systemPrompt, params.Prompt)

	result, err := chains.Call(ctx, executor, map[string]any{
		"input": fullPrompt,
	})
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "agent execution failed")
	}

	answer, ok := result["output"].(string)
	if !ok {
		return nil, &errs.Error{Code: errs.Internal, Message: "agent returned unexpected response format"}
	}

	return &AgentResponse{
		Message: answer,
		Success: true,
	}, nil
}
