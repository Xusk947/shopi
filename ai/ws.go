package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"encore.app/auth"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	wsWriteWait  = 10 * time.Second
	wsReadWait   = 60 * time.Second
	wsPingPeriod = 30 * time.Second
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// ChatSession holds conversation state for a WebSocket chat (for RAG/streaming).
type ChatSession struct {
	SessionID string    `json:"session_id"`
	ShopID    string    `json:"shop_id,omitempty"`
	UserID    string    `json:"-"` // set when token is validated (for saving messages to chat_embeddings)
	CreatedAt time.Time `json:"created_at"`
}

var (
	sessionMu   sync.RWMutex
	sessionStore = make(map[string]*ChatSession)
)

func getOrCreateSession(sessionID, shopID string) *ChatSession {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	if sessionID == "" {
		sessionID = uuid.New().String()
	}
	if s, ok := sessionStore[sessionID]; ok {
		if shopID != "" {
			s.ShopID = shopID
		}
		return s
	}
	s := &ChatSession{SessionID: sessionID, ShopID: shopID, CreatedAt: time.Now()}
	sessionStore[sessionID] = s
	return s
}

// ChatTurn is one message in the conversation history (for context window).
type ChatTurn struct {
	Role    string `json:"role"`    // "user" | "assistant"
	Content string `json:"content"`
}

// IncomingChatMessage is the JSON shape sent from the client over WebSocket.
type IncomingChatMessage struct {
	Message   string     `json:"message"`
	ShopID    string     `json:"shop_id,omitempty"`
	SessionID string     `json:"session_id,omitempty"`
	Provider  string     `json:"provider,omitempty"`
	Model     string     `json:"model,omitempty"`
	History   []ChatTurn `json:"history,omitempty"` // previous turns so the model keeps context
}

// OutgoingChatEvent is sent to the client (response, chunk, tool_start, tool_result).
type OutgoingChatEvent struct {
	Type    string `json:"type"` // "response" | "text_chunk" | "tool_start" | "tool_result" | "error"
	Message string `json:"message,omitempty"`
	Success bool   `json:"success,omitempty"`
	Payload any    `json:"payload,omitempty"`
}

// ChatWS handles WebSocket connections for the AI chat (RPC-style streaming: agent response is streamed as text_chunk events, not a single POST).
// Query params: shop_id, session_id. Optional: token (auth) for shop-scoped operations — dashboard sends cookie automatically on same-origin WS.
// Client sends JSON: { "message": "...", "shop_id": "...", "provider": "gemini" }. Replies: session, text_chunk, response, tool_start, tool_result, error.
//
//encore:api public raw method=GET path=/ai/chat/ws
func ChatWS(w http.ResponseWriter, req *http.Request) {
	sessionID := req.URL.Query().Get("session_id")
	shopID := req.URL.Query().Get("shop_id")

	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	conn.SetReadLimit(64 << 10)
	_ = conn.SetReadDeadline(time.Now().Add(wsReadWait))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(wsReadWait))
		return nil
	})

	session := getOrCreateSession(sessionID, shopID)
	// Resolve user from token (cookie or Authorization) so we can save messages to chat_embeddings for RAG.
	if session.UserID == "" {
		token := getTokenFromRequest(req)
		if token != "" {
			if resp, err := auth.ValidateToken(req.Context(), &auth.ValidateTokenParams{Token: token}); err == nil {
				sessionMu.Lock()
				session.UserID = resp.UserID
				sessionMu.Unlock()
			}
		}
	}
	_ = writeJSON(conn, OutgoingChatEvent{
		Type:    "session",
		Payload: map[string]string{"session_id": session.SessionID, "shop_id": session.ShopID},
	})

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var in IncomingChatMessage
		if err := json.Unmarshal(data, &in); err != nil {
			_ = writeJSON(conn, OutgoingChatEvent{Type: "error", Message: "invalid JSON"})
			continue
		}
		if in.Message == "" {
			continue
		}
		if in.ShopID != "" {
			session.ShopID = in.ShopID
		}
		if in.SessionID != "" {
			session.SessionID = in.SessionID
		}
		provider := in.Provider
		if provider == "" {
			provider = ProviderGemini
		}

		ctx := req.Context()
		llm, err := NewLLM(ctx, provider, in.Model)
		if err != nil {
			_ = writeJSON(conn, OutgoingChatEvent{Type: "error", Message: err.Error()})
			continue
		}

		// Stream agent response over WS (RPC streaming): each LLM chunk → text_chunk event, then response with full text.
		onChunk := func(ctx context.Context, chunk []byte) error {
			if len(chunk) == 0 {
				return nil
			}
			return writeJSON(conn, OutgoingChatEvent{Type: "text_chunk", Message: string(chunk)})
		}
		fullText, err := runAgentStreaming(ctx, llm, in.Message, session.ShopID, nil, in.History, onChunk, defaultService, session.UserID)
		if err != nil {
			_ = writeJSON(conn, OutgoingChatEvent{Type: "error", Message: err.Error()})
			continue
		}
		_ = writeJSON(conn, OutgoingChatEvent{
			Type:    "response",
			Message: fullText,
			Success: true,
		})
		// Save user message to chat_embeddings for RAG (when we have user and shop context).
		if defaultService != nil && session.UserID != "" && session.ShopID != "" && strings.TrimSpace(in.Message) != "" {
			_ = defaultService.saveChatMessageForRAG(ctx, session.UserID, session.ShopID, in.Message)
		}
		_ = conn.SetReadDeadline(time.Now().Add(wsReadWait))
	}
}

func writeJSON(conn *websocket.Conn, v interface{}) error {
	_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
	return conn.WriteJSON(v)
}

// getTokenFromRequest reads the Encore auth token from the request (cookie encore_token or Authorization: Bearer).
func getTokenFromRequest(req *http.Request) string {
	if c, err := req.Cookie("encore_token"); err == nil && c.Value != "" {
		return c.Value
	}
	s := req.Header.Get("Authorization")
	if strings.HasPrefix(strings.TrimSpace(s), "Bearer ") {
		return strings.TrimSpace(s[7:])
	}
	return ""
}
