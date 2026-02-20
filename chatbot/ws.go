package chatbot

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"encore.app/auth"
	"github.com/coder/websocket"
)

// getTokenFromRequest reads the Encore auth token from cookie or Authorization header.
func getTokenFromRequest(r *http.Request) string {
	if c, err := r.Cookie("encore_token"); err == nil && c.Value != "" {
		return c.Value
	}
	s := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.TrimSpace(s), "Bearer ") {
		return strings.TrimSpace(s[7:])
	}
	return ""
}

// ChatWS — WebSocket для чата. Клиент уже аутентифицирован (cookie/header). Общение через конверты.
//
//encore:api public raw method=GET path=/chatbot/ws
func ChatWS(w http.ResponseWriter, r *http.Request) {
	token := getTokenFromRequest(r)
	if token == "" {
		http.Error(w, "unauthorized: token required", http.StatusUnauthorized)
		return
	}
	resp, err := auth.ValidateToken(r.Context(), &auth.ValidateTokenParams{Token: token})
	if err != nil {
		http.Error(w, "unauthorized: invalid or expired session", http.StatusUnauthorized)
		return
	}
	userID := resp.UserID

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	defer conn.Close(websocket.StatusInternalError, "")

	ctx := r.Context()
	conn.SetReadLimit(64 << 10)

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}

		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			writeWSError(conn, ctx, "invalid envelope json")
			continue
		}

		switch env.Event {
		case EventPing:
			// keepalive, no response
			continue
		case EventListChats:
			handleListChats(conn, ctx, userID, env.Payload)
		case EventLoadChat:
			handleLoadChat(conn, ctx, userID, env.Payload)
		case EventSendMessage:
			handleSendMessage(conn, ctx, userID, token, env.Payload)
		case EventCreateChat:
			// Новый чат создаётся только через send_message с пустым chat_id (название из сообщения).
			writeWSError(conn, ctx, "use send_message with empty chat_id to start a new chat")
		default:
			writeWSError(conn, ctx, "unknown event: "+env.Event)
		}
	}
}

func writeWSEnvelope(conn *websocket.Conn, ctx context.Context, env Envelope) error {
	data, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return conn.Write(ctx, websocket.MessageText, data)
}

func writeWSError(conn *websocket.Conn, ctx context.Context, message string) {
	_ = writeWSEnvelope(conn, ctx, EnvelopeError(message))
}

func handleListChats(conn *websocket.Conn, ctx context.Context, userID string, payload json.RawMessage) {
	var p ListChatsPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		writeWSError(conn, ctx, "invalid list_chats payload")
		return
	}
	if svc == nil {
		writeWSError(conn, ctx, "service not initialized")
		return
	}
	chats, err := svc.ListChats(ctx, userID, p.ShopID)
	if err != nil {
		writeWSError(conn, ctx, err.Error())
		return
	}
	_ = writeWSEnvelope(conn, ctx, EnvelopeChatList(chats))
}

func handleLoadChat(conn *websocket.Conn, ctx context.Context, userID string, payload json.RawMessage) {
	var p LoadChatPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		writeWSError(conn, ctx, "invalid load_chat payload")
		return
	}
	if p.ChatID == "" {
		writeWSError(conn, ctx, "chat_id required")
		return
	}
	if svc == nil {
		writeWSError(conn, ctx, "service not initialized")
		return
	}
	ownerID, err := svc.GetChatUserID(ctx, p.ChatID)
	if err != nil || ownerID != userID {
		writeWSError(conn, ctx, "chat not found or access denied")
		return
	}
	messages, err := svc.ListMessages(ctx, p.ChatID, 100)
	if err != nil {
		writeWSError(conn, ctx, err.Error())
		return
	}
	_ = writeWSEnvelope(conn, ctx, EnvelopeHistory(messages))
}

func handleSendMessage(conn *websocket.Conn, ctx context.Context, userID, authToken string, payload json.RawMessage) {
	var p SendMessagePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		writeWSError(conn, ctx, "invalid send_message payload")
		return
	}
	if p.Content == "" {
		writeWSError(conn, ctx, "content required")
		return
	}
	if svc == nil {
		writeWSError(conn, ctx, "service not initialized")
		return
	}
	// Новый чат: chat_id пустой или "new" — создаём чат с названием из сообщения, затем обрабатываем как обычное сообщение.
	if p.ChatID == "" || p.ChatID == "new" {
		if p.ShopID == "" {
			writeWSError(conn, ctx, "shop_id required for new chat")
			return
		}
		title := titleFromContent(p.Content)
		id, shopID, outTitle, err := svc.CreateChat(ctx, userID, p.ShopID, title)
		if err != nil {
			writeWSError(conn, ctx, err.Error())
			return
		}
		p.ChatID = id
		p.ShopID = shopID
		_ = writeWSEnvelope(conn, ctx, EnvelopeChatCreated(id, shopID, outTitle))
	} else {
		ownerID, err := svc.GetChatUserID(ctx, p.ChatID)
		if err != nil || ownerID != userID {
			writeWSError(conn, ctx, "chat not found or access denied")
			return
		}
	}
	runSendMessage(conn, ctx, svc, userID, authToken, &p)
}

// titleFromContent обрезает текст сообщения для названия чата (первая строка или до 80 символов).
func titleFromContent(content string) string {
	const maxTitleLen = 80
	content = strings.TrimSpace(content)
	if content == "" {
		return "Новый чат"
	}
	if idx := strings.Index(content, "\n"); idx >= 0 {
		content = strings.TrimSpace(content[:idx])
	}
	runes := []rune(content)
	if len(runes) <= maxTitleLen {
		return content
	}
	// Обрезка по границе слова по возможности.
	head := runes[:maxTitleLen]
	lastSpace := -1
	for i := len(head) - 1; i >= maxTitleLen/2; i-- {
		if head[i] == ' ' {
			lastSpace = i
			break
		}
	}
	if lastSpace > 0 {
		head = head[:lastSpace]
	}
	return strings.TrimSpace(string(head)) + "…"
}
