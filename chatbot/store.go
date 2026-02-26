package chatbot

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ListChats returns chats for user and shop, ordered by updated_at desc.
func (s *Service) ListChats(ctx context.Context, userID, shopID string) ([]ChatListItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, shop_id, title, updated_at
		FROM chats
		WHERE user_id = $1 AND shop_id = $2
		ORDER BY updated_at DESC
	`, userID, shopID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChatListItem
	for rows.Next() {
		var c ChatListItem
		var id uuid.UUID
		if err := rows.Scan(&id, &c.ShopID, &c.Title, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.ID = id.String()
		out = append(out, c)
	}
	return out, rows.Err()
}

// CreateChat creates a chat and returns its id, shop_id, title.
func (s *Service) CreateChat(ctx context.Context, userID, shopID, title string) (id, outShopID, outTitle string, err error) {
	if title == "" {
		title = "..."
	}
	var chatID uuid.UUID
	err = s.db.QueryRow(ctx, `
		INSERT INTO chats (user_id, shop_id, title)
		VALUES ($1, $2, $3)
		RETURNING id, shop_id, title
	`, userID, shopID, title).Scan(&chatID, &outShopID, &outTitle)
	if err != nil {
		return "", "", "", err
	}
	return chatID.String(), outShopID, outTitle, nil
}

// GetChatUserID returns the user_id of the chat owner if the chat exists, else empty string and no error.
func (s *Service) GetChatUserID(ctx context.Context, chatID string) (string, error) {
	var userID string
	err := s.db.QueryRow(ctx, `SELECT user_id FROM chats WHERE id = $1`, chatID).Scan(&userID)
	if err != nil {
		return "", err
	}
	return userID, nil
}

// ListMessages returns the last N messages for a chat, oldest first.
func (s *Service) ListMessages(ctx context.Context, chatID string, limit int) ([]HistoryMessage, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(ctx, `
		SELECT id, role, content, image_ids, tool_calls, created_at
		FROM messages
		WHERE chat_id = $1
		ORDER BY created_at ASC
		LIMIT $2
	`, chatID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HistoryMessage
	for rows.Next() {
		var m HistoryMessage
		var id uuid.UUID
		var toolCallsRaw *string
		if err := rows.Scan(&id, &m.Role, &m.Content, &m.ImageIDs, &toolCallsRaw, &m.CreatedAt); err != nil {
			return nil, err
		}
		m.ID = id.String()
		if toolCallsRaw != nil && *toolCallsRaw != "" {
			_ = json.Unmarshal([]byte(*toolCallsRaw), &m.ToolCalls)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AddMessage inserts a message and returns its id and created_at.
func (s *Service) AddMessage(ctx context.Context, chatID, role, content string, imageIDs []string, toolCalls []HistoryToolCall) (id string, createdAt time.Time, err error) {
	var toolCallsJSON *string
	if len(toolCalls) > 0 {
		b, _ := json.Marshal(toolCalls)
		s := string(b)
		toolCallsJSON = &s
	}
	var msgID uuid.UUID
	err = s.db.QueryRow(ctx, `
		INSERT INTO messages (chat_id, role, content, image_ids, tool_calls)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`, chatID, role, content, imageIDs, toolCallsJSON).Scan(&msgID, &createdAt)
	if err != nil {
		return "", time.Time{}, err
	}
	_, err = s.db.Exec(ctx, `UPDATE chats SET updated_at = NOW() WHERE id = $1`, chatID)
	if err != nil {
		return msgID.String(), createdAt, err
	}
	return msgID.String(), createdAt, nil
}

// GetMessagesForContext returns messages for the chat, trimmed to maxTotalChars (oldest dropped).
// Used to build history for ai (limit 100k characters).
func (s *Service) GetMessagesForContext(ctx context.Context, chatID string, maxTotalChars int) ([]HistoryMessage, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, role, content, image_ids, tool_calls, created_at
		FROM messages
		WHERE chat_id = $1
		ORDER BY created_at ASC
		LIMIT 500
	`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []HistoryMessage
	var total int
	for rows.Next() {
		var m HistoryMessage
		var id uuid.UUID
		var toolCallsRaw *string
		if err := rows.Scan(&id, &m.Role, &m.Content, &m.ImageIDs, &toolCallsRaw, &m.CreatedAt); err != nil {
			return nil, err
		}
		m.ID = id.String()
		if toolCallsRaw != nil && *toolCallsRaw != "" {
			_ = json.Unmarshal([]byte(*toolCallsRaw), &m.ToolCalls)
		}
		list = append(list, m)
		total += len(m.Content)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if total <= maxTotalChars {
		return list, nil
	}
	// Drop oldest messages until within limit.
	for len(list) > 0 && total > maxTotalChars {
		total -= len(list[0].Content)
		list = list[1:]
	}
	return list, nil
}
