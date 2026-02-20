package ai

import (
	"encoding/json"

	"encore.app/ai/core"
)

// Envelope — конверт для WebSocket: тип события + типизированный payload.
type Envelope struct {
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
}

// Имена событий (client → server).
const (
	EventChat = "chat"
	EventPing = "ping"
)

// Имена событий (server → client).
const (
	EventTextChunk = "text_chunk"
	EventDone     = "done"
	EventError    = "error"
)

// ChatPayload — payload события "chat" (клиент отправляет запрос в чат).
type ChatPayload struct {
	Query       string            `json:"query"`
	ShopID      string            `json:"shop_id,omitempty"`
	History     []ChatTurn        `json:"history,omitempty"`
	PageContext *core.PageContext `json:"page_context,omitempty"`
}

// ChatTurn — один ход в истории (user/assistant).
type ChatTurn struct {
	Role     string   `json:"role"`    // "user" | "assistant"
	Content  string   `json:"content"`
	ImageIDs []string `json:"image_ids,omitempty"`
}

// TextChunkPayload — payload события "text_chunk" (кусок ответа ИИ).
type TextChunkPayload struct {
	Text string `json:"text"`
}

// DonePayload — payload события "done" (стрим завершён).
type DonePayload struct {
	TasksCompleted int `json:"tasks_completed,omitempty"`
}

// ErrorPayload — payload события "error".
type ErrorPayload struct {
	Message string `json:"message"`
}

// EnvelopeChat создаёт конверт для отправки клиенту: text_chunk.
func EnvelopeTextChunk(text string) (Envelope, error) {
	p, err := json.Marshal(TextChunkPayload{Text: text})
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{Event: EventTextChunk, Payload: p}, nil
}

// EnvelopeDone создаёт конверт "done".
func EnvelopeDone(tasksCompleted int) (Envelope, error) {
	p, err := json.Marshal(DonePayload{TasksCompleted: tasksCompleted})
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{Event: EventDone, Payload: p}, nil
}

// EnvelopeError создаёт конверт "error".
func EnvelopeError(message string) (Envelope, error) {
	p, err := json.Marshal(ErrorPayload{Message: message})
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{Event: EventError, Payload: p}, nil
}
