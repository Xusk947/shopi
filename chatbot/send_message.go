package chatbot

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

const contextMaxChars = 100_000

// aiStreamRequest — body for POST to ai internal stream.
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
	_, _, err := s.AddMessage(ctx, p.ChatID, "user", p.Content, p.ImageIDs)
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
	bodyBytes, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, streamURL, bytes.NewReader(bodyBytes))
	if err != nil {
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("failed to create request: "+err.Error()))
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	client := &http.Client{}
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

	// 4. Read SSE and forward to WebSocket
	var fullText strings.Builder
	var tasksCompleted int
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
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("stream read error: "+err.Error()))
		return
	}

	// 5. Send done and persist assistant message
	_ = writeWSEnvelope(conn, ctx, EnvelopeDone(tasksCompleted))
	assistantContent := fullText.String()
	_, _, err = s.AddMessage(ctx, p.ChatID, "assistant", assistantContent, nil)
	if err != nil {
		// best-effort: we already streamed to user
		_ = writeWSEnvelope(conn, ctx, EnvelopeError("failed to save assistant message: "+err.Error()))
	}
}
