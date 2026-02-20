package ai

import "time"

// AgentParams is the input for the Agent endpoint.
type AgentParams struct {
	Prompt   string   `json:"prompt"`
	ShopID   string   `json:"shop_id,omitempty"`   // Optional, if already in a shop context
	ImageIDs []string `json:"image_ids,omitempty"`
	// Provider and Model are chosen by the backend based on availability and configuration
}

// AgentResponse is the response from the Agent endpoint.
type AgentResponse struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

// EmbedParams is the input for the Embed endpoint (text + images → vectors).
type EmbedParams struct {
	Texts  []string `json:"texts,omitempty"`
	Images []string `json:"images,omitempty"` // base64-encoded image data
}

// EmbedResponse returns 768-d vectors in Nomic shared latent space (for RAG/storage).
type EmbedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Dimension  int         `json:"dimension"`
}

// GetRecentChatMessagesParams is the input for listing recent user messages stored for RAG.
type GetRecentChatMessagesParams struct {
	ShopID string `json:"shop_id,omitempty"` // optional filter by shop
	Limit  int    `json:"limit,omitempty"`   // default 50, max 100
}

// ChatMessageEntry is one stored user message (from chat_embeddings). Full dialogue (assistant replies) is not stored on the server.
type ChatMessageEntry struct {
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// GetRecentChatMessagesResponse is the response for GetRecentChatMessages (Encore requires named struct for API response).
type GetRecentChatMessagesResponse struct {
	Messages []ChatMessageEntry `json:"messages"`
}
