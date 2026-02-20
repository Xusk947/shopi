package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"encore.app/auth"
	"encore.app/media"
	"encore.app/products"
	encauth "encore.dev/beta/auth"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/tmc/langchaingo/llms"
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

const maxChatImagesPerMessage = 10

// IncomingChatMessage is the JSON shape sent from the client over WebSocket.
type IncomingChatMessage struct {
	Message       string     `json:"message"`
	ImageIDs      []string   `json:"image_ids,omitempty"` // up to 10 media IDs (from media upload); AI can see and answer about them
	ShopID        string     `json:"shop_id,omitempty"`
	SessionID     string     `json:"session_id,omitempty"`
	// Provider and Model are chosen by the backend based on availability and configuration
	History       []ChatTurn `json:"history,omitempty"`   // previous turns so the model keeps context
	PageType      string     `json:"page_type,omitempty"` // e.g. "product", "products", "orders"
	PageProductID string    `json:"page_product_id,omitempty"` // when on product edit page: product ID so AI gets product data
}

// OutgoingChatEvent is sent to the client (response, chunk, tool_start, tool_result, thinking).
type OutgoingChatEvent struct {
	Type    string `json:"type"` // "response" | "text_chunk" | "tool_start" | "tool_result" | "thinking" | "error"
	Message string `json:"message,omitempty"`
	Success bool   `json:"success,omitempty"`
	Payload any    `json:"payload,omitempty"`
}

// ChatWS handles WebSocket connections for the AI chat (RPC-style streaming: agent response is streamed as text_chunk events, not a single POST).
// Query params: shop_id, session_id. Optional: token (auth) for shop-scoped operations — dashboard sends cookie automatically on same-origin WS.
// Client sends JSON: { "message": "...", "image_ids": ["id1", ...], "shop_id": "...", "history": [...] }. Replies: session, thinking, text_chunk, response, tool_start, tool_result, error.
// Provider and model are chosen by the backend automatically.
//
// Context storage: session (session_id, shop_id, user_id) is kept in process memory (sessionStore). Conversation history is not stored on the server; the client sends history with each message (e.g. from localStorage). Encore Redis is not used for chat context.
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
		if in.Message == "" && len(in.ImageIDs) == 0 {
			continue
		}
		userPrompt := strings.TrimSpace(in.Message)
		if userPrompt == "" {
			userPrompt = DefaultImagePrompt
		}
		if len(in.ImageIDs) > maxChatImagesPerMessage {
			in.ImageIDs = in.ImageIDs[:maxChatImagesPerMessage]
		}
		reqCtx := req.Context()
		imageParts := fetchImagePartsForChat(reqCtx, in.ImageIDs)
		if in.ShopID != "" {
			session.ShopID = in.ShopID
		}
		if in.SessionID != "" {
			session.SessionID = in.SessionID
		}
		pageContext := buildPageContext(reqCtx, session, in.PageType, in.PageProductID)

		// Backend selects the best available LLM provider automatically
		llm, err := selectAndCreateLLM(reqCtx)
		if err != nil {
			_ = writeJSON(conn, OutgoingChatEvent{Type: "error", Message: err.Error()})
			continue
		}

		// Send "thinking" event before starting generation (after LLM is ready)
		_ = writeJSON(conn, OutgoingChatEvent{
			Type: "thinking",
		})

		var fullText string
		usedAgent := false // true = runAgentOnce, false = runAgentStreaming
		// Когда есть shop и прикреплённые фото — запускаем агента с инструментами (create_product, update_product с image_ids),
		// стримим вывод через text_chunk. Иначе стримим ответ без инструментов.
		if session.ShopID != "" && len(in.ImageIDs) > 0 {
			usedAgent = true
			if session.UserID == "" {
				_ = writeJSON(conn, OutgoingChatEvent{Type: "error", Message: ErrorAuthRequired})
				continue
			}
			user, errUser := auth.GetUserByID(reqCtx, &auth.GetUserByIDParams{UserID: session.UserID})
			if errUser != nil || user == nil {
				_ = writeJSON(conn, OutgoingChatEvent{Type: "error", Message: ErrorUserNotFound})
				continue
			}
			agentCtx := encauth.WithContext(reqCtx, encauth.UID(session.UserID), &auth.AuthData{User: user, Token: ""})
			onChunk := func(ctx context.Context, chunk []byte) error {
				if len(chunk) == 0 {
					return nil
				}
				return writeJSON(conn, OutgoingChatEvent{Type: "text_chunk", Message: string(chunk)})
			}
			toolCallbacks := &AgentToolCallbacks{
				OnToolStart: func(name, input string) {
					_ = writeJSON(conn, OutgoingChatEvent{
						Type:    "tool_start",
						Message: name,
						Payload: map[string]string{"tool": name, "input": input},
					})
				},
				OnToolResult: func(result string) {
					_ = writeJSON(conn, OutgoingChatEvent{
						Type:    "tool_result",
						Message: result,
						Payload: map[string]string{"result": result},
					})
				},
			}
			onEntityUpdated := func(entity, id string) {
				_ = writeJSON(conn, OutgoingChatEvent{
					Type:    "entity_updated",
					Payload: map[string]string{"entity": entity, "id": id},
				})
			}
			fullText, err = runAgentOnce(agentCtx, llm, userPrompt, session.ShopID, GetAgentTools(agentCtx, session.ShopID, onEntityUpdated), in.ImageIDs, pageContext, onChunk, toolCallbacks)
			if err != nil {
				_ = writeJSON(conn, OutgoingChatEvent{Type: "error", Message: err.Error()})
				continue
			}
		} else {
			onChunk := func(ctx context.Context, chunk []byte) error {
				if len(chunk) == 0 {
					return nil
				}
				return writeJSON(conn, OutgoingChatEvent{Type: "text_chunk", Message: string(chunk)})
			}
			fullText, err = runAgentStreaming(reqCtx, llm, userPrompt, session.ShopID, imageParts, in.ImageIDs, in.History, pageContext, onChunk, defaultService, session.UserID)
			if err != nil {
				_ = writeJSON(conn, OutgoingChatEvent{Type: "error", Message: err.Error()})
				continue
			}
		}
		// Only send response if we have content or tool calls were made
		// If fullText is empty and no tool calls, it means generation failed silently
		if fullText != "" {
			_ = writeJSON(conn, OutgoingChatEvent{
				Type:    "response",
				Message: fullText,
				Success: true,
			})
		} else {
			// If no content was generated, send an error to inform the client
			source := "streaming"
			if usedAgent {
				source = "agent"
			}
			log.Printf("[ai] chat empty response: source=%s shop_id=%q user_prompt_len=%d",
				source, session.ShopID, len(userPrompt))
			_ = writeJSON(conn, OutgoingChatEvent{
				Type:    "error",
				Message: "No response generated. Please try again.",
				Payload: map[string]string{"source": source}, // for debugging: "agent" | "streaming"
			})
		}
		// Save user message to chat_embeddings for RAG (when we have user and shop context). Text only; images are not embedded for RAG here.
		if defaultService != nil && session.UserID != "" && session.ShopID != "" && userPrompt != "" {
			_ = defaultService.saveChatMessageForRAG(reqCtx, session.UserID, session.ShopID, userPrompt)
		}
		_ = conn.SetReadDeadline(time.Now().Add(wsReadWait))
	}
}

func writeJSON(conn *websocket.Conn, v interface{}) error {
	_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
	return conn.WriteJSON(v)
}

// fetchImagePartsForChat fetches image bytes from media for the given IDs and returns ContentParts for the LLM (nil on any error).
func fetchImagePartsForChat(ctx context.Context, imageIDs []string) []llms.ContentPart {
	if len(imageIDs) == 0 {
		return nil
	}
	var parts []llms.ContentPart
	for _, id := range imageIDs {
		if id == "" {
			continue
		}
		resp, err := media.GetImageBytes(ctx, id)
		if err != nil || resp == nil || resp.Data == "" {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(resp.Data)
		if err != nil || len(data) == 0 {
			continue
		}
		mime := resp.MimeType
		if mime == "" {
			mime = "image/jpeg"
		}
		parts = append(parts, llms.BinaryPart(mime, data))
	}
	return parts
}

// buildPageContext returns a string describing the user's current page for the AI (e.g. product data when on product edit page).
func buildPageContext(reqCtx context.Context, session *ChatSession, pageType, pageProductID string) string {
	if pageType != "product" || pageProductID == "" || session.UserID == "" {
		return ""
	}
	user, err := auth.GetUserByID(reqCtx, &auth.GetUserByIDParams{UserID: session.UserID})
	if err != nil || user == nil {
		return ""
	}
	authCtx := encauth.WithContext(reqCtx, encauth.UID(session.UserID), &auth.AuthData{User: user, Token: ""})
	product, err := products.GetProduct(authCtx, pageProductID)
	if err != nil || product == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(PageContextProductHeader)
	b.WriteString("- id: " + product.ID + "\n")
	b.WriteString("- title: " + product.Title + "\n")
	if product.Description != nil && *product.Description != "" {
		b.WriteString("- description: " + *product.Description + "\n")
	}
	b.WriteString("- status: " + string(product.Status) + "\n")
	if len(product.Tags) > 0 {
		b.WriteString("- tags: " + strings.Join(product.Tags, ", ") + "\n")
	}
	if product.Vendor != nil {
		b.WriteString("- vendor: " + *product.Vendor + "\n")
	}
	if product.ProductType != nil {
		b.WriteString("- product_type: " + *product.ProductType + "\n")
	}
	if len(product.Variants) > 0 {
		b.WriteString("- variants: ")
		for i, v := range product.Variants {
			if i > 0 {
				b.WriteString("; ")
			}
			priceStr := "—"
			if v.Price != nil {
				priceStr = fmt.Sprintf("%.2f", *v.Price)
			}
			b.WriteString(fmt.Sprintf("{id:%s, title:%s, price:%s}", v.ID, v.Title, priceStr))
		}
		b.WriteString("\n")
	}
	if len(product.Options) > 0 {
		b.WriteString("- options: ")
		for i, o := range product.Options {
			if i > 0 {
				b.WriteString("; ")
			}
			vals := make([]string, len(o.Values))
			for j, v := range o.Values {
				vals[j] = v.Value
			}
			b.WriteString(fmt.Sprintf("{id:%s, name:%s, values:[%s]}", o.ID, o.Name, strings.Join(vals, ",")))
		}
		b.WriteString("\n")
	}
	if len(product.ImageIDs) > 0 {
		b.WriteString("- image_ids: " + strings.Join(product.ImageIDs, ", ") + "\n")
	}
	return b.String()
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
