package chatbot

import (
	"encoding/json"
	"time"
)

// Envelope is a WebSocket envelope: event type + typed payload.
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
	EventAgentStep   = "agent_step"
	EventToolStart   = "tool_start"
	EventToolResult  = "tool_result"
	EventError       = "error"
)

// ListChatsPayload is sent by the client to list chats for a shop_id.
type ListChatsPayload struct {
	ShopID string `json:"shop_id"`
}

// CreateChatPayload is sent by the client to create a chat.
type CreateChatPayload struct {
	ShopID string `json:"shop_id"`
	Title  string `json:"title,omitempty"`
}

// LoadChatPayload is sent by the client to open a chat and load its history.
type LoadChatPayload struct {
	ChatID string `json:"chat_id"`
}

// PageContext is the frontend page context.
type PageContext struct {
	Type      string `json:"type"`
	Route     string `json:"route,omitempty"`
	ProductID string `json:"product_id,omitempty"`
}

// SendMessagePayload is sent by the client to send a message.
// For a new chat: chat_id is empty, shop_id and content are required; the chat title is derived from content (trimmed).
// image_ids are media IDs from the media service (CreateUploadURL → upload → CompleteUpload) to include images with the request.
type SendMessagePayload struct {
	ChatID      string       `json:"chat_id"` // empty or "new" creates a new chat with this message
	Content     string       `json:"content"`
	ShopID      string       `json:"shop_id,omitempty"`
	ImageIDs    []string     `json:"image_ids,omitempty"` // media IDs from the media service
	PageContext *PageContext `json:"page_context,omitempty"`
}

// ChatListItem is a single chat item in the list.
type ChatListItem struct {
	ID        string    `json:"id"`
	ShopID    string    `json:"shop_id"`
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChatListPayload is sent by the server as a chat list response.
type ChatListPayload struct {
	Chats []ChatListItem `json:"chats"`
}

// ChatCreatedPayload is sent by the server when a chat is created.
type ChatCreatedPayload struct {
	ID     string `json:"id"`
	ShopID string `json:"shop_id"`
	Title  string `json:"title"`
}

// HistoryToolCall is a single tool call within an assistant message.
type HistoryToolCall struct {
	Name   string `json:"name"`
	Input  string `json:"input,omitempty"`
	Result string `json:"result,omitempty"`
}

// HistoryMessage is a single message in the chat history.
type HistoryMessage struct {
	ID        string            `json:"id"`
	Role      string            `json:"role"`
	Content   string            `json:"content"`
	ImageIDs  []string          `json:"image_ids,omitempty"`
	ToolCalls []HistoryToolCall `json:"tool_calls,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

// HistoryPayload is sent by the server with the loaded history for load_chat.
type HistoryPayload struct {
	Messages []HistoryMessage `json:"messages"`
}

// TextChunkPayload is sent by the server as a streaming text chunk.
type TextChunkPayload struct {
	Text string `json:"text"`
}

// DonePayload is sent by the server to indicate the end of the response stream.
type DonePayload struct {
	TasksCompleted int `json:"tasks_completed,omitempty"`
}

// ErrorPayload is sent by the server on error.
type ErrorPayload struct {
	Message string `json:"message"`
}

// AgentStepPayload is sent by the server to report which agent is running and with what task.
type AgentStepPayload struct {
	Agent string `json:"agent"`
	Task  string `json:"task"`
}

// ToolStartPayload is sent by the server when a tool call starts.
type ToolStartPayload struct {
	ToolName  string `json:"tool_name"`
	Input     string `json:"input,omitempty"`
	AgentType string `json:"agent_type,omitempty"`
}

// ToolResultPayload is sent by the server when a tool call finishes.
type ToolResultPayload struct {
	ToolName  string `json:"tool_name"`
	Output    string `json:"output,omitempty"`
	AgentType string `json:"agent_type,omitempty"`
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

// EnvelopeAgentStep creates server envelope agent_step (which agent + task for UI).
func EnvelopeAgentStep(agent, task string) Envelope {
	return Envelope{Event: EventAgentStep, Payload: mustMarshal(AgentStepPayload{Agent: agent, Task: task})}
}

// EnvelopeToolStart creates server envelope tool_start (forwarded from AI stream).
func EnvelopeToolStart(toolName, input, agentType string) Envelope {
	return Envelope{Event: EventToolStart, Payload: mustMarshal(ToolStartPayload{ToolName: toolName, Input: input, AgentType: agentType})}
}

// EnvelopeToolResult creates server envelope tool_result (forwarded from AI stream).
func EnvelopeToolResult(toolName, output, agentType string) Envelope {
	return Envelope{Event: EventToolResult, Payload: mustMarshal(ToolResultPayload{ToolName: toolName, Output: output, AgentType: agentType})}
}
