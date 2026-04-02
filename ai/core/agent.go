package core

import (
	"context"
)

// PageContext is the context of the current page where the user is.
type PageContext struct {
	Type      string `json:"type"`                // "theme_editor" | "product_editor"
	Route     string `json:"route,omitempty"`     // e.g. "/products/slug"
	ProductID string `json:"product_id,omitempty"` // e.g. UUID
}

// Message is a single chat history message (framework-agnostic).
type Message struct {
	Role     string   `json:"role"`
	Content  string   `json:"content"`
	ImageIDs []string `json:"image_ids,omitempty"`
}

// StreamCallback is called for each new text chunk from the model.
type StreamCallback func(ctx context.Context, chunk []byte) error

// Agent is the shared contract for all agents.
type Agent interface {
	Name() string
	Execute(ctx context.Context, history []Message, query string, onToken StreamCallback) error
}
