package ai

import (
	"encoding/json"

	"encore.app/ai/core"
)

// Envelope is a WebSocket envelope: event type + typed payload.
type Envelope struct {
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
}

// Event names (client → server).
const (
	EventChat = "chat"
	EventPing = "ping"
)

// Event names (server → client).
const (
	EventTextChunk = "text_chunk"
	EventDone     = "done"
	EventError    = "error"
)

// ChatPayload is the payload for the "chat" event (client sends a chat request).
type ChatPayload struct {
	Query       string            `json:"query"`
	ShopID      string            `json:"shop_id,omitempty"`
	History     []ChatTurn        `json:"history,omitempty"`
	PageContext *core.PageContext `json:"page_context,omitempty"`
}

// ChatTurn is a single turn in history (user/assistant).
type ChatTurn struct {
	Role     string   `json:"role"`    // "user" | "assistant"
	Content  string   `json:"content"`
	ImageIDs []string `json:"image_ids,omitempty"`
}

// TextChunkPayload is the payload for the "text_chunk" event (a streamed text chunk).
type TextChunkPayload struct {
	Text string `json:"text"`
}

// DonePayload is the payload for the "done" event (stream completed).
type DonePayload struct {
	TasksCompleted int `json:"tasks_completed,omitempty"`
}

// ErrorPayload is the payload for the "error" event.
type ErrorPayload struct {
	Message string `json:"message"`
}

// EnvelopeTextChunk creates a text_chunk envelope for the client.
func EnvelopeTextChunk(text string) (Envelope, error) {
	p, err := json.Marshal(TextChunkPayload{Text: text})
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{Event: EventTextChunk, Payload: p}, nil
}

// EnvelopeDone creates a "done" envelope.
func EnvelopeDone(tasksCompleted int) (Envelope, error) {
	p, err := json.Marshal(DonePayload{TasksCompleted: tasksCompleted})
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{Event: EventDone, Payload: p}, nil
}

// EnvelopeError creates an "error" envelope.
func EnvelopeError(message string) (Envelope, error) {
	p, err := json.Marshal(ErrorPayload{Message: message})
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{Event: EventError, Payload: p}, nil
}
