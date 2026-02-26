package chatbot

import (
	"encoding/json"
	"time"
)

// Envelope — конверт для WebSocket: тип события + типизированный payload.
type Envelope struct {
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
}

// Client → server event names.
const (
	EventListChats   = "list_chats"
	EventCreateChat  = "create_chat"
	EventLoadChat    = "load_chat"
	EventSendMessage = "send_message"
	EventPing        = "ping"
)

// Server → client event names.
const (
	EventChatList    = "chat_list"
	EventChatCreated = "chat_created"
	EventHistory     = "history"
	EventTextChunk   = "text_chunk"
	EventDone        = "done"
	EventToolStart   = "tool_start"
	EventToolResult  = "tool_result"
	EventError       = "error"
)

// ListChatsPayload — client: список чатов по shop_id.
type ListChatsPayload struct {
	ShopID string `json:"shop_id"`
}

// CreateChatPayload — client: создать чат.
type CreateChatPayload struct {
	ShopID string `json:"shop_id"`
	Title  string `json:"title,omitempty"`
}

// LoadChatPayload — client: открыть чат, подгрузить историю.
type LoadChatPayload struct {
	ChatID string `json:"chat_id"`
}

// PageContext — контекст страницы (frontend).
type PageContext struct {
	Type      string `json:"type"`
	Route     string `json:"route,omitempty"`
	ProductID string `json:"product_id,omitempty"`
}

// SendMessagePayload — client: отправить сообщение.
// Для нового чата: chat_id пустой, обязательны shop_id и content; название чата берётся из content (обрезается).
// image_ids — медиа из сервиса media (CreateUploadURL → upload → CompleteUpload); модель получит изображения (вопрос по картинке, «установи это как фото товара» и т.д.).
type SendMessagePayload struct {
	ChatID      string       `json:"chat_id"` // пустой или "new" = создать новый чат с этим сообщением
	Content     string       `json:"content"`
	ShopID      string       `json:"shop_id,omitempty"`
	ImageIDs    []string     `json:"image_ids,omitempty"` // media IDs из media service
	PageContext *PageContext `json:"page_context,omitempty"`
}

// ChatListItem — один чат в списке.
type ChatListItem struct {
	ID        string    `json:"id"`
	ShopID    string    `json:"shop_id"`
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChatListPayload — server: список чатов.
type ChatListPayload struct {
	Chats []ChatListItem `json:"chats"`
}

// ChatCreatedPayload — server: чат создан.
type ChatCreatedPayload struct {
	ID     string `json:"id"`
	ShopID string `json:"shop_id"`
	Title  string `json:"title"`
}

// HistoryToolCall — один вызов инструмента в сообщении ассистента.
type HistoryToolCall struct {
	Name   string `json:"name"`
	Input  string `json:"input,omitempty"`
	Result string `json:"result,omitempty"`
}

// HistoryMessage — одно сообщение в истории.
type HistoryMessage struct {
	ID        string            `json:"id"`
	Role      string            `json:"role"`
	Content   string            `json:"content"`
	ImageIDs  []string          `json:"image_ids,omitempty"`
	ToolCalls []HistoryToolCall `json:"tool_calls,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

// HistoryPayload — server: загруженная история при load_chat.
type HistoryPayload struct {
	Messages []HistoryMessage `json:"messages"`
}

// TextChunkPayload — server: кусок ответа ИИ.
type TextChunkPayload struct {
	Text string `json:"text"`
}

// DonePayload — server: конец ответа.
type DonePayload struct {
	TasksCompleted int `json:"tasks_completed,omitempty"`
}

// ErrorPayload — server: ошибка.
type ErrorPayload struct {
	Message string `json:"message"`
}

// ToolStartPayload — server (phase 2): начало вызова инструмента.
type ToolStartPayload struct {
	ToolName string `json:"tool_name"`
	Input    string `json:"input,omitempty"`
}

// ToolResultPayload — server (phase 2): результат инструмента.
type ToolResultPayload struct {
	ToolName string `json:"tool_name"`
	Output   string `json:"output,omitempty"`
}

func mustMarshal(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// EnvelopeChatList creates server envelope chat_list.
func EnvelopeChatList(chats []ChatListItem) Envelope {
	return Envelope{Event: EventChatList, Payload: mustMarshal(ChatListPayload{Chats: chats})}
}

// EnvelopeChatCreated creates server envelope chat_created.
func EnvelopeChatCreated(id, shopID, title string) Envelope {
	return Envelope{Event: EventChatCreated, Payload: mustMarshal(ChatCreatedPayload{ID: id, ShopID: shopID, Title: title})}
}

// EnvelopeHistory creates server envelope history.
func EnvelopeHistory(messages []HistoryMessage) Envelope {
	return Envelope{Event: EventHistory, Payload: mustMarshal(HistoryPayload{Messages: messages})}
}

// EnvelopeTextChunk creates server envelope text_chunk.
func EnvelopeTextChunk(text string) Envelope {
	return Envelope{Event: EventTextChunk, Payload: mustMarshal(TextChunkPayload{Text: text})}
}

// EnvelopeDone creates server envelope done.
func EnvelopeDone(tasksCompleted int) Envelope {
	return Envelope{Event: EventDone, Payload: mustMarshal(DonePayload{TasksCompleted: tasksCompleted})}
}

// EnvelopeError creates server envelope error.
func EnvelopeError(message string) Envelope {
	return Envelope{Event: EventError, Payload: mustMarshal(ErrorPayload{Message: message})}
}

// EnvelopeToolStart creates server envelope tool_start (forwarded from AI stream).
func EnvelopeToolStart(toolName, input string) Envelope {
	return Envelope{Event: EventToolStart, Payload: mustMarshal(ToolStartPayload{ToolName: toolName, Input: input})}
}

// EnvelopeToolResult creates server envelope tool_result (forwarded from AI stream).
func EnvelopeToolResult(toolName, output string) Envelope {
	return Envelope{Event: EventToolResult, Payload: mustMarshal(ToolResultPayload{ToolName: toolName, Output: output})}
}
