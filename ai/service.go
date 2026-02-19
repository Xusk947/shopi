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
	"github.com/tmc/langchaingo/callbacks"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/schema"
	"github.com/tmc/langchaingo/tools"
)

// MaxContextChars is the max size of conversation context (system + history + current message) in runes.
const MaxContextChars = 50_000

// toValidUTF8 ensures s is valid UTF-8 for Gemini (proto rejects invalid UTF-8 in Part.text).
func toValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "\uFFFD")
}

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

// GetRecentChatMessagesParams is the input for listing recent user messages stored for RAG.
type GetRecentChatMessagesParams struct {
	ShopID string `json:"shop_id,omitempty"` // optional filter by shop
	Limit  int    `json:"limit,omitempty"`   // default 50, max 100
}

// ChatMessageEntry is one stored user message (from chat_embeddings). Full dialogue (assistant replies) is not stored on the server.
type ChatMessageEntry struct {
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// GetRecentChatMessagesResponse is the response for GetRecentChatMessages (Encore requires named struct for API response).
type GetRecentChatMessagesResponse struct {
	Messages []ChatMessageEntry `json:"messages"`
}

// GetRecentChatMessages returns the most recent user messages saved for RAG (chat_embeddings, type=text).
// Use for debugging or inspecting "last dialogue" — only user messages are stored; assistant responses and full transcript live on the client (e.g. localStorage).
//
//encore:api auth method=GET path=/ai/chat/recent
func (s *Service) GetRecentChatMessages(ctx context.Context, params *GetRecentChatMessagesParams) (*GetRecentChatMessagesResponse, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	limit := params.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	var rows *sqldb.Rows
	var err error
	if params.ShopID != "" {
		rows, err = s.db.Query(ctx, `
			SELECT text_content, created_at FROM chat_embeddings
			WHERE user_id = $1 AND shop_id = $2 AND type = 'text'
			ORDER BY created_at DESC LIMIT $3
		`, userID, params.ShopID, limit)
	} else {
		rows, err = s.db.Query(ctx, `
			SELECT text_content, created_at FROM chat_embeddings
			WHERE user_id = $1 AND type = 'text'
			ORDER BY created_at DESC LIMIT $2
		`, userID, limit)
	}
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query chat messages")
	}
	defer rows.Close()
	var out []ChatMessageEntry
	for rows.Next() {
		var e ChatMessageEntry
		if err := rows.Scan(&e.Text, &e.CreatedAt); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan row")
		}
		out = append(out, e)
	}
	return &GetRecentChatMessagesResponse{Messages: out}, nil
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

	answer, err := runAgentOnce(ctx, llm, params.Prompt, params.ShopID, GetAgentTools(ctx, params.ShopID, nil), params.ImageIDs, "", nil, nil)
	if err != nil {
		return nil, err
	}
	return &AgentResponse{Message: answer, Success: true}, nil
}

// AgentToolCallbacks is used to notify when the agent starts a tool call or finishes (for UI tool_start/tool_result events).
type AgentToolCallbacks struct {
	callbacks.SimpleHandler
	OnToolStart  func(name, input string) // called when executor is about to run a tool (HandleAgentAction)
	OnToolResult func(result string)     // called when agent finishes (HandleAgentFinish); result is the final answer
}

func (c *AgentToolCallbacks) HandleAgentAction(ctx context.Context, action schema.AgentAction) {
	if c.OnToolStart != nil {
		c.OnToolStart(action.Tool, action.ToolInput)
	}
}

func (c *AgentToolCallbacks) HandleAgentFinish(ctx context.Context, finish schema.AgentFinish) {
	if c.OnToolResult != nil {
		if out, ok := finish.ReturnValues["output"].(string); ok {
			c.OnToolResult(out)
		} else {
			c.OnToolResult("")
		}
	}
}

func imageIDsJSONForExample(ids []string) string {
	if len(ids) == 0 {
		return "[]"
	}
	return `["` + strings.Join(ids, `","`) + `"]`
}

// agentFormatInstructions reinforce the exact tool-call format so Gemini (and other LLMs) do not output Python/code.
const agentFormatInstructions = `Use the following format:

Question: the input question you must answer
Thought: you should always think about what to do
Action: the action to take, should be one of [ {{.tool_names}} ]
Action Input: a single line of valid JSON only (e.g. {"title":"Product","description":"...","price":99.99} for create_product). No code, no print(), no other text.
Observation: the result of the action
... (this Thought/Action/Action Input/Observation can repeat N times)
Thought: I now know the final answer
Final Answer: the final answer to the original input question

You MUST use exactly "Action:" and "Action Input:" as above. Action Input must be raw JSON only.`

// runAgentOnce runs the agent with the given LLM and tools; used by Agent and ChatWS.
// If onStreamChunk is non-nil, LLM output is streamed via the callback (e.g. for WebSocket text_chunk events).
// If toolCallbacks is non-nil, OnToolStart/OnToolResult are called so the client can show tool invocation UI.
// pageContext is optional text describing the user's current page (e.g. product data when on product edit page).
func runAgentOnce(ctx context.Context, llm llms.Model, userPrompt, shopID string, agentTools []tools.Tool, imageIDs []string, pageContext string, onStreamChunk func(context.Context, []byte) error, toolCallbacks *AgentToolCallbacks) (string, error) {
	oneShot := agents.NewOneShotAgent(llm, agentTools, agents.WithMaxIterations(5), agents.WithPromptFormatInstructions(agentFormatInstructions))
	agent := newFallbackAgent(oneShot, agentTools) // fallback parses Python-like tool calls when ReAct parse fails
	executor := agents.NewExecutor(agent, agents.WithParserErrorHandler(agents.NewParserErrorHandler(func(err string) string {
		return "Use only 'Action:' and 'Action Input:' with valid JSON. Example: Action: update_theme\nAction Input: {\"primary_color\":\"#FF8C00\"}. Do not use Python or function call syntax."
	})))
	if toolCallbacks != nil {
		executor.CallbacksHandler = toolCallbacks
	}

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
	if pageContext != "" {
		systemPrompt += pageContext
	}
	systemPrompt += `

**Tool calling (mandatory format):** To call a tool you MUST output exactly:
Thought: [your reasoning]
Action: <tool_name>
Action Input: <valid JSON string for that tool>
Do NOT output Python code, print(), or function call syntax like update_theme(...). Only the exact lines "Action:" and "Action Input:" with valid JSON.

Example (create product):
Thought: The user wants to create a product. I will use the create_product tool.
Action: create_product
Action Input: {"title":"Nike Shoes","description":"Test product","price":99.99,"image_ids":` + imageIDsJSONForExample(imageIDs) + `}
Observation: (wait for the result)

Example (change theme color to orange):
Thought: The user wants an orange theme. I will use the update_theme tool.
Action: update_theme
Action Input: {"primary_color":"#FF8C00"}
Observation: (wait for the result)`

	systemPrompt += "\n\nWhen creating pages and components, follow the design system guidelines above. Use proper component templates, layout patterns, and design tokens."

	fullPrompt := fmt.Sprintf("%s\n\nUser request: %s", toValidUTF8(systemPrompt), toValidUTF8(userPrompt))

	opts := []chains.ChainCallOption{}
	if onStreamChunk != nil {
		opts = append(opts, chains.WithStreamingFunc(onStreamChunk))
	}
	result, err := chains.Call(ctx, executor, map[string]any{"input": fullPrompt}, opts...)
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
// imageParts are optional image content parts (from BinaryPart) to attach to the user message; the model can see and answer about them.
// imageIDs are the media IDs of attached images; when the user wants to create a product from these photos or add them to a product, they can use these IDs in the dashboard (create/edit product → image_ids).
// When svc is non-nil and shopID is set, unified RAG (chat + theme_chunks + product_chunks + rules) is run and the retrieved block is added to the system prompt.
func runAgentStreaming(
	ctx context.Context,
	llm llms.Model,
	userPrompt, shopID string,
	imageParts []llms.ContentPart,
	imageIDs []string,
	history []ChatTurn,
	pageContext string,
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

**Your RAG knowledge:** You have access to retrieved context that is injected below in sections "From your chat history", "From theme/pages", "From product catalog", and "From guidelines". Use this context to answer accurately: cite or follow the snippets when relevant (e.g. design tokens, routes, product info). If the user asks about their shop's pages or products, the retrieved theme and product snippets are the most up-to-date reference. Do not invent structure that is not in the guidelines.

Current Context:`
	if shopID != "" {
		systemPrompt += fmt.Sprintf("\n- Shop ID: %s", shopID)
	}
	if len(imageParts) > 0 {
		systemPrompt += fmt.Sprintf("\n- The user attached %d image(s) to their message; they are included in the last message. Describe, compare, or use them as requested.", len(imageParts))
	}
	if pageContext != "" {
		systemPrompt += pageContext
	}
	if len(imageIDs) > 0 {
		systemPrompt += fmt.Sprintf("\n- **Media IDs of attached images (for products):** %v. When the user wants to use these photos in a product, tell them they can: 1) Create a new product in the dashboard and add these images by media IDs, or 2) Edit an existing product and set image_ids to these IDs. You can list the IDs so the user can copy them.", imageIDs)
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

	systemPrompt = toValidUTF8(systemPrompt)
	userPrompt = toValidUTF8(userPrompt)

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
			Role: role, Parts: []llms.ContentPart{llms.TextContent{Text: toValidUTF8(t.Content)}},
		})
	}
	lastUserParts := []llms.ContentPart{llms.TextContent{Text: userPrompt}}
	if len(imageParts) > 0 {
		lastUserParts = append(lastUserParts, imageParts...)
	}
	messages = append(messages, llms.MessageContent{
		Role: llms.ChatMessageTypeHuman, Parts: lastUserParts,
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
