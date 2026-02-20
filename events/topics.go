// Package events declares Pub/Sub topics for RAG indexing.
// Publishers: shops, products. Subscriber: ai (embed + index only; no callbacks).
package events

import "encore.dev/pubsub"

// ThemePageUpdated is published when a theme page is created or updated. AI embeds Snippet and indexes.
type ThemePageUpdated struct {
	ShopID   string `json:"shop_id"`
	ThemeID  string `json:"theme_id"`
	Route    string `json:"route"`
	Snippet  string `json:"snippet"` // Page content (e.g. MDX body or plain text) to embed.
}

// ThemeComponentUpdated is published when a theme component is created or updated. AI embeds Snippet and indexes.
type ThemeComponentUpdated struct {
	ShopID       string `json:"shop_id"`
	ThemeID      string `json:"theme_id"`
	ComponentKey string `json:"component_key"`
	Snippet      string `json:"snippet"`
}

// ProductUpdated is published when a product is created or updated (products → ai indexer).
// Includes fields needed for RAG indexing so the subscriber does not need to call back into products (no auth in subscription).
type ProductUpdated struct {
	ProductID   string   `json:"product_id"`
	ShopID      string   `json:"shop_id"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Vendor      *string  `json:"vendor,omitempty"`
	ProductType *string  `json:"product_type,omitempty"`
}

var (
	ThemePageUpdatedTopic = pubsub.NewTopic[*ThemePageUpdated]("theme-page-updated", pubsub.TopicConfig{
		DeliveryGuarantee: pubsub.AtLeastOnce,
	})
	ThemeComponentUpdatedTopic = pubsub.NewTopic[*ThemeComponentUpdated]("theme-component-updated", pubsub.TopicConfig{
		DeliveryGuarantee: pubsub.AtLeastOnce,
	})
	ProductUpdatedTopic = pubsub.NewTopic[*ProductUpdated]("product-updated", pubsub.TopicConfig{
		DeliveryGuarantee: pubsub.AtLeastOnce,
	})
)
