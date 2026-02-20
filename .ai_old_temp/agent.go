package ai

import (
	"context"
	"fmt"
	"log"
	"strings"
	"unicode/utf8"

	"encore.dev/beta/errs"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/callbacks"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/schema"
	"github.com/tmc/langchaingo/tools"
)


// AgentToolCallbacks is used to notify when the agent starts a tool call or finishes (for UI tool_start/tool_result events).
type AgentToolCallbacks struct {
	callbacks.SimpleHandler
	OnThinkingStart func()              // called when agent starts thinking (before any generation)
	OnToolStart     func(name, input string) // called when executor is about to run a tool (HandleAgentAction)
	OnToolResult    func(result string)      // called when agent finishes (HandleAgentFinish); result is the final answer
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

// buildSystemPrompt builds the system prompt for agent execution.
func buildSystemPrompt(shopID string, imageIDs []string, pageContext string) string {
	prompt := SystemPromptBase + LoadInstructions(RoleDefault) + "\n\nCurrent Context:"
	if shopID != "" {
		prompt += fmt.Sprintf("\n- Shop ID: %s", shopID)
	}
	if len(imageIDs) > 0 {
		prompt += fmt.Sprintf("\n- Available images (%d): %v", len(imageIDs), imageIDs)
	}
	if pageContext != "" {
		prompt += pageContext
	}
	
	toolInstructions := strings.ReplaceAll(ToolCallingInstructions, "{{.image_ids_example}}", imageIDsJSONForExample(imageIDs))
	prompt += toolInstructions + SystemPromptFooter
	return prompt
}

// buildSystemPromptWithRAG builds the system prompt for streaming agent with RAG support.
func buildSystemPromptWithRAG(shopID string, imageParts []llms.ContentPart, imageIDs []string, pageContext string) string {
	prompt := SystemPromptBase + LoadInstructions(RoleDefault) + "\n\n" + SystemPromptRAGIntro + "Current Context:"
	if shopID != "" {
		prompt += fmt.Sprintf("\n- Shop ID: %s", shopID)
	}
	if len(imageParts) > 0 {
		prompt += fmt.Sprintf("\n- The user attached %d image(s) to their message; they are included in the last message. Describe, compare, or use them as requested.", len(imageParts))
	}
	if pageContext != "" {
		prompt += pageContext
	}
	if len(imageIDs) > 0 {
		prompt += fmt.Sprintf(MediaIDsInstruction, imageIDs)
	}
	return prompt
}

// runAgentOnce runs the agent with the given LLM and tools; used by Agent and ChatWS.
// If onStreamChunk is non-nil, LLM output is streamed via the callback (e.g. for WebSocket text_chunk events).
// If toolCallbacks is non-nil, OnToolStart/OnToolResult are called so the client can show tool invocation UI.
// pageContext is optional text describing the user's current page (e.g. product data when on product edit page).
func runAgentOnce(ctx context.Context, llm llms.Model, userPrompt, shopID string, agentTools []tools.Tool, imageIDs []string, pageContext string, onStreamChunk func(context.Context, []byte) error, toolCallbacks *AgentToolCallbacks) (string, error) {
	oneShot := agents.NewOneShotAgent(llm, agentTools, agents.WithMaxIterations(10), agents.WithPromptFormatInstructions(AgentFormatInstructions))
	agent := newFallbackAgent(oneShot, agentTools) // fallback parses Python-like tool calls when ReAct parse fails
	executor := agents.NewExecutor(agent, agents.WithParserErrorHandler(agents.NewParserErrorHandler(func(err string) string {
		return AgentParserError
	})))
	if toolCallbacks != nil {
		executor.CallbacksHandler = toolCallbacks
	}

	systemPrompt := buildSystemPrompt(shopID, imageIDs, pageContext)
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
	if answer == "" {
		log.Printf("[ai] runAgentOnce: agent returned empty string (max iterations or no final answer)")
	}
	return answer, nil
}

// buildMessages constructs the message list for LLM from system prompt, user prompt, history, and images.
func buildMessages(systemPrompt, userPrompt string, history []ChatTurn, imageParts []llms.ContentPart) []llms.MessageContent {
	messages := make([]llms.MessageContent, 0, 2+len(history))
	messages = append(messages, llms.MessageContent{
		Role: llms.ChatMessageTypeSystem,
		Parts: []llms.ContentPart{llms.TextContent{Text: systemPrompt}},
	})
	
	for _, t := range history {
		role := llms.ChatMessageTypeHuman
		if t.Role == "assistant" {
			role = llms.ChatMessageTypeAI
		}
		messages = append(messages, llms.MessageContent{
			Role: role,
			Parts: []llms.ContentPart{llms.TextContent{Text: toValidUTF8(t.Content)}},
		})
	}
	
	lastUserParts := []llms.ContentPart{llms.TextContent{Text: userPrompt}}
	if len(imageParts) > 0 {
		lastUserParts = append(lastUserParts, imageParts...)
	}
	messages = append(messages, llms.MessageContent{
		Role: llms.ChatMessageTypeHuman,
		Parts: lastUserParts,
	})
	
	return messages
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
	systemPrompt := buildSystemPromptWithRAG(shopID, imageParts, imageIDs, pageContext)
	
	// RAG: retrieve from chat, theme_chunks, product_chunks (one embedder call) and add to context.
	if svc != nil && shopID != "" && strings.TrimSpace(userPrompt) != "" {
		ragResult, _ := svc.RetrieveForChat(ctx, userID, shopID, userPrompt, DefaultRetrieveForChatLimits())
		if ragResult != nil {
			const perSection = 400
			if block := FormatRelevantContext(ragResult, perSection); block != "" {
				systemPrompt += block
			}
		}
	}
	systemPrompt += SystemPromptFooter

	systemPrompt = toValidUTF8(systemPrompt)
	userPrompt = toValidUTF8(userPrompt)

	systemLen := utf8.RuneCountInString(systemPrompt)
	currentLen := utf8.RuneCountInString(userPrompt)
	trimmed := trimHistoryToFit(history, systemLen, currentLen, MaxContextChars)

	messages := buildMessages(systemPrompt, userPrompt, trimmed, imageParts)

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
	out := string(buf)
	if out == "" {
		log.Printf("[ai] runAgentStreaming: LLM returned no content and no streamed chunks (choices=%d)",
			len(resp.Choices))
	}
	return out, nil
}
