package core

import (
	"context"
)

// PageContext — контекст текущей страницы, где находится пользователь.
type PageContext struct {
	Type      string `json:"type"`                // "theme_editor" | "product_editor"
	Route     string `json:"route,omitempty"`     // e.g. "/products/slug"
	ProductID string `json:"product_id,omitempty"` // e.g. UUID
}

// Message — одно сообщение в истории чата (без привязки к LangChain/Genkit).
type Message struct {
	Role     string   `json:"role"`
	Content  string   `json:"content"`
	ImageIDs []string `json:"image_ids,omitempty"`
}

// StreamCallback вызывается для каждого нового куска текста от ИИ.
type StreamCallback func(ctx context.Context, chunk []byte) error

// Agent — единый контракт для всех агентов.
type Agent interface {
	Name() string
	Execute(ctx context.Context, history []Message, query string, onToken StreamCallback) error
}
