package chatbot

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

const contextMaxChars = 100_000

// aiStreamRequest -  body for POST to ai internal stream.
type aiStreamRequest struct {
	Query       string       `json:"query"`
	ShopID      string       `json:"shop_id,omitempty"`
	History     []aiTurn     `json:"history,omitempty"`
	ImageIDs    []string     `json:"image_ids,omitempty"`
	PageContext *PageContext `json:"page_context,omitempty"`
}

type aiTurn struct {
	Role     string   `json:"role"`
	Content  string   `json:"content"`
	ImageIDs []string `json:"image_ids,omitempty"`
}

// filterValidMediaUUIDs returns only elements that are valid UUIDs (media IDs from media service).
func filterValidMediaUUIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, err := uuid.Parse(id); err != nil {
			continue
		}
		out = append(out, id)
	}
	return out
}

func runSendMessage(conn *websocket.Conn, ctx context.Context, s *Service, userID, authToken string, p *SendMessagePayload) {
	// 1. Persist user message
	_, _, err := s.AddMessage(ctx, p.ChatID, "user", p.Content, p.ImageIDs, nil)
	if err != nil {
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("failed to save message: "+err.Error()))
		return
	}

	// 2. Build context (last N messages within 100k chars); last message is the current query
	messages, err := s.GetMessagesForContext(ctx, p.ChatID, contextMaxChars)
	if err != nil {
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("failed to load context: "+err.Error()))
		return
	}
	if len(messages) == 0 {
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("no messages in context"))
		return
	}
	query := messages[len(messages)-1].Content
	historyMsgs := messages[:len(messages)-1]
	history := make([]aiTurn, 0, len(historyMsgs))
	for _, m := range historyMsgs {
		history = append(history, aiTurn{Role: m.Role, Content: m.Content, ImageIDs: m.ImageIDs})
	}

	shopID := p.ShopID
	if shopID == "" {
		shopID = ""
	}

	// 3. POST to ai internal stream
	baseURL := os.Getenv("ENCORE_API_URL")
	if baseURL == "" {
		baseURL = "http://localhost:4000"
	}
	streamURL := strings.TrimSuffix(baseURL, "/") + "/internal/chat/stream"

	// Only pass valid media UUIDs; drop any non-UUID (e.g. raw base64/data URL sent by mistake)
	imageIDs := filterValidMediaUUIDs(p.ImageIDs)
	body := aiStreamRequest{
		Query:       query,
		ShopID:      shopID,
		History:     history,
		ImageIDs:    imageIDs,
		PageContext: p.PageContext,
	}
	// Use a context that is not canceled when the WebSocket is closed, so that AI and tool
	// calls (e.g. create_product_variant) complete even if the client disconnects mid-stream.
	// Otherwise we get "context canceled" in products service and the response is cut off.
	reqCtx := context.WithoutCancel(ctx)
	bodyBytes, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, streamURL, bytes.NewReader(bodyBytes))
	if err != nil {
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("failed to create request: "+err.Error()))
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	// Long timeout for AI stream (tool calls + images can take minutes)
	client := &http.Client{Timeout: 5 * 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("failed to call ai: "+err.Error()))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("ai returned status: "+resp.Status))
		return
	}

	// 4. Read SSE and forward to WebSocket; accumulate tool calls for history
	var fullText strings.Builder
	var tasksCompleted int
	var toolCalls []HistoryToolCall
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(nil, 1024*1024)
	var currentEvent string
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "event: ") {
			currentEvent = strings.TrimPrefix(line, "event: ")
			continue
		}
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			switch currentEvent {
			case "error":
				var msg string
				_ = json.Unmarshal([]byte(data), &msg)
				if msg == "" {
					msg = data
				}
				_ = writeWSEnvelope(conn, ctx, EnvelopeError(msg))
				return
			case "done":
				var done struct {
					TasksCompleted int `json:"tasks_completed"`
				}
				_ = json.Unmarshal([]byte(data), &done)
				tasksCompleted = done.TasksCompleted
			case "agent_step":
				var ae struct {
					Agent string `json:"agent"`
					Task  string `json:"task"`
				}
				if json.Unmarshal([]byte(data), &ae) == nil {
					_ = writeWSEnvelope(conn, ctx, EnvelopeAgentStep(ae.Agent, ae.Task))
				}
			case "tool_start":
				var te struct {
					ToolName  string `json:"tool_name"`
					Input     string `json:"input"`
					AgentType string `json:"agent_type"`
				}
				if json.Unmarshal([]byte(data), &te) == nil {
					toolCalls = append(toolCalls, HistoryToolCall{Name: te.ToolName, Input: te.Input})
					_ = writeWSEnvelope(conn, ctx, EnvelopeToolStart(te.ToolName, te.Input, te.AgentType))
				}
			case "tool_result":
				var te struct {
					ToolName  string `json:"tool_name"`
					Output    string `json:"output"`
					AgentType string `json:"agent_type"`
				}
				if json.Unmarshal([]byte(data), &te) == nil {
					if len(toolCalls) > 0 {
						toolCalls[len(toolCalls)-1].Result = te.Output
					}
					_ = writeWSEnvelope(conn, ctx, EnvelopeToolResult(te.ToolName, te.Output, te.AgentType))
				}
			default:
				var chunk string
				if err := json.Unmarshal([]byte(data), &chunk); err != nil {
					chunk = strings.Trim(data, `"`)
				}
				if chunk != "" {
					fullText.WriteString(chunk)
					_ = writeWSEnvelope(conn, ctx, EnvelopeTextChunk(chunk))
				}
			}
			currentEvent = ""
		}
	}
	if err := scanner.Err(); err != nil {
		msg := "The connection was interrupted. Please try sending the message again."
		if fullText.Len() > 0 || len(toolCalls) > 0 {
			// Partial response -  save it so user doesn't lose context (tool blocks stay visible)
			assistantContent := fullText.String()
			// Don't save a "response truncated" marker as message text -  the error is already in the error envelope;
			// empty content shows only tool cards without a redundant bubble.
			_, _, _ = s.AddMessage(ctx, p.ChatID, "assistant", assistantContent, nil, toolCalls)
			msg = "The response was cut off. A partial response was saved. Please try sending again."
		}
		_ = writeWSEnvelope(conn, ctx, EnvelopeError(msg))
		return
	}

	// 5. Send done and persist assistant message (with tool_calls for history)
	_ = writeWSEnvelope(conn, ctx, EnvelopeDone(tasksCompleted))
	assistantContent := fullText.String()
	_, _, err = s.AddMessage(ctx, p.ChatID, "assistant", assistantContent, nil, toolCalls)
	if err != nil {
		// best-effort: we already streamed to user
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("failed to save assistant message: "+err.Error()))
	}
}
