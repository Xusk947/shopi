package ai

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/tools"
)

// MaxContextChars is the max size of conversation context (system + history + current message) in runes.
const MaxContextChars = 50_000

// MaxRAGContextChars is the max size of the retrieved chat context block in runes (avoid lost-in-the-middle).
const MaxRAGContextChars = 1_500

var secrets struct {
	OpenAIAPIKey string
	GoogleAPIKey string // for Gemini
	KimiAPIKey   string // for Kimi (OpenAI-compatible)
	KimiBaseURL  string // e.g. https://api.moonshot.cn/v1
}

var aiDB = sqldb.NewDatabase("ai", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

//encore:service
type Service struct {
	db *sqldb.Database
}

// defaultService is set in initService so raw handlers (e.g. ChatWS) can use it for RAG and saving.
var defaultService *Service

func initService() (*Service, error) {
	s := &Service{db: aiDB}
	defaultService = s
	go runStartupChecks()
	return s, nil
}

// runStartupChecks runs once after a short delay to verify embedder, populate rule_chunks, and log readiness.
func runStartupChecks() {
	time.Sleep(3 * time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if _, err := CallEmbedder(ctx, []string{"startup check"}, nil); err != nil {
		log.Printf("[ai] startup: embedder unreachable (will retry on first use): %v", err)
		return
	}
	log.Printf("[ai] startup: embedder OK, indexer subscriptions ready")
	if defaultService != nil {
		defaultService.ensureRuleChunksPopulated(ctx)
	}
}

type AgentParams struct {
	Prompt   string   `json:"prompt"`
	ShopID   string   `json:"shop_id,omitempty"`   // Optional, if already in a shop context
	ImageIDs []string `json:"image_ids,omitempty"`
	Provider string   `json:"provider,omitempty"`  // openai, gemini, kimi (default: gemini)
	Model    string   `json:"model,omitempty"`      // optional model override
}

type AgentResponse struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

// EmbedParams is the input for the Embed endpoint (text + images → vectors).
type EmbedParams struct {
	Texts  []string `json:"texts,omitempty"`
	Images []string `json:"images,omitempty"` // base64-encoded image data
}

// EmbedResponse returns 768-d vectors in Nomic shared latent space (for RAG/storage).
type EmbedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Dimension  int         `json:"dimension"`
}

// Embed returns embeddings for the given texts and/or images via the Rust embedder service.
// Vectors are in the same 768-d space and can be stored for RAG or similarity search.
//
//encore:api auth method=POST path=/ai/embed
func (s *Service) Embed(ctx context.Context, params *EmbedParams) (*EmbedResponse, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	embeddings, err := CallEmbedder(ctx, params.Texts, params.Images)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "embedder call failed")
	}
	return &EmbedResponse{
		Embeddings: embeddings,
		Dimension:  768,
	}, nil
}

// Agent handles AI-driven shop management and creation.
//
//encore:api auth method=POST path=/ai/agent
func (s *Service) Agent(ctx context.Context, params *AgentParams) (*AgentResponse, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	provider := params.Provider
	if provider == "" {
		provider = ProviderGemini
	}
	llm, err := NewLLM(ctx, provider, params.Model)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to initialize LLM")
	}

	answer, err := runAgentOnce(ctx, llm, params.Prompt, params.ShopID, GetAgentTools(ctx, params.ShopID), params.ImageIDs)
	if err != nil {
		return nil, err
	}
	return &AgentResponse{Message: answer, Success: true}, nil
}

// runAgentOnce runs the agent with the given LLM and tools; used by Agent and ChatWS.
func runAgentOnce(ctx context.Context, llm llms.Model, userPrompt, shopID string, agentTools []tools.Tool, imageIDs []string) (string, error) {
	agent := agents.NewOneShotAgent(llm, agentTools, agents.WithMaxIterations(5))
	executor := agents.NewExecutor(agent)

	systemPrompt := `You are an expert shop management and design system assistant. You can:
- Create shops and products
- Create pages with routes (static like "/about" or dynamic like "/products/[id]")
- Update theme colors and styles
- Create and configure components with proper templates
- Add components to page sections with appropriate layouts

` + LoadInstructions(RoleDefault) + `

Current Context:`
	if shopID != "" {
		systemPrompt += fmt.Sprintf("\n- Shop ID: %s", shopID)
	}
	if len(imageIDs) > 0 {
		systemPrompt += fmt.Sprintf("\n- Available images (%d): %v", len(imageIDs), imageIDs)
	}
	systemPrompt += "\n\nWhen creating pages and components, follow the design system guidelines above. Use proper component templates, layout patterns, and design tokens."

	fullPrompt := fmt.Sprintf("%s\n\nUser request: %s", systemPrompt, userPrompt)

	result, err := chains.Call(ctx, executor, map[string]any{"input": fullPrompt})
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "agent execution failed")
	}
	answer, ok := result["output"].(string)
	if !ok {
		return "", &errs.Error{Code: errs.Internal, Message: "agent returned unexpected response format"}
	}
	return answer, nil
}

// trimHistoryToFit keeps the most recent turns so that systemLen + history + currentMsg ≤ maxRunes.
// Returns a slice of turns (oldest first) that fits; may be a sub-slice of history.
func trimHistoryToFit(history []ChatTurn, systemLen, currentLen, maxRunes int) []ChatTurn {
	budget := maxRunes - systemLen - currentLen
	if budget <= 0 {
		return nil
	}
	total := 0
	start := 0
	for i := len(history) - 1; i >= 0; i-- {
		turnLen := utf8.RuneCountInString(history[i].Content) + 50 // rough overhead per message
		if total+turnLen > budget {
			start = i + 1
			break
		}
		total += turnLen
		if i == 0 {
			start = 0
			break
		}
	}
	return history[start:]
}

// runAgentStreaming runs the agent with streaming: each LLM chunk is sent via onChunk.
// history is optional prior turns (user/assistant) so the model keeps dialogue context; trimmed to MaxContextChars.
// When svc is non-nil and shopID is set, unified RAG (chat + theme_chunks + product_chunks) is run and the retrieved block is added to the system prompt.
func runAgentStreaming(
	ctx context.Context,
	llm llms.Model,
	userPrompt, shopID string,
	imageIDs []string,
	history []ChatTurn,
	onChunk func(ctx context.Context, chunk []byte) error,
	svc *Service,
	userID string,
) (fullText string, err error) {
	systemPrompt := `You are an expert shop management and design system assistant. You can:
- Create shops and products
- Create pages with routes (static like "/about" or dynamic like "/products/[id]")
- Update theme colors and styles
- Create and configure components with proper templates
- Add components to page sections with appropriate layouts

` + LoadInstructions(RoleDefault) + `

Current Context:`
	if shopID != "" {
		systemPrompt += fmt.Sprintf("\n- Shop ID: %s", shopID)
	}
	if len(imageIDs) > 0 {
		systemPrompt += fmt.Sprintf("\n- Available images (%d): %v", len(imageIDs), imageIDs)
	}
	// RAG: retrieve from chat, theme_chunks, product_chunks (one embedder call) and add to context.
	if svc != nil && shopID != "" && strings.TrimSpace(userPrompt) != "" {
		ragResult, _ := svc.RetrieveForChat(ctx, userID, shopID, userPrompt, DefaultRetrieveForChatLimits())
		if ragResult != nil {
			// Split budget: chat/theme/product/guidelines ~400 each (total cap ~MaxRAGContextChars).
			const perSection = 400
			if block := FormatRelevantContext(ragResult, perSection); block != "" {
				systemPrompt += block
			}
		}
	}
	systemPrompt += "\n\nWhen creating pages and components, follow the design system guidelines above. Use proper component templates, layout patterns, and design tokens."

	systemLen := utf8.RuneCountInString(systemPrompt)
	currentLen := utf8.RuneCountInString(userPrompt)
	trimmed := trimHistoryToFit(history, systemLen, currentLen, MaxContextChars)

	messages := make([]llms.MessageContent, 0, 2+len(trimmed))
	messages = append(messages, llms.MessageContent{
		Role: llms.ChatMessageTypeSystem, Parts: []llms.ContentPart{llms.TextContent{Text: systemPrompt}},
	})
	for _, t := range trimmed {
		role := llms.ChatMessageTypeHuman
		if t.Role == "assistant" {
			role = llms.ChatMessageTypeAI
		}
		messages = append(messages, llms.MessageContent{
			Role: role, Parts: []llms.ContentPart{llms.TextContent{Text: t.Content}},
		})
	}
	messages = append(messages, llms.MessageContent{
		Role: llms.ChatMessageTypeHuman, Parts: []llms.ContentPart{llms.TextContent{Text: userPrompt}},
	})

	var buf []byte
	opts := []llms.CallOption{
		llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
			buf = append(buf, chunk...)
			return onChunk(ctx, chunk)
		}),
	}

	resp, err := llm.GenerateContent(ctx, messages, opts...)
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "agent streaming failed")
	}
	if len(resp.Choices) > 0 && resp.Choices[0].Content != "" {
		return resp.Choices[0].Content, nil
	}
	return string(buf), nil
}
