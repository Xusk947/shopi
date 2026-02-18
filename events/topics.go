// Package events declares Pub/Sub topics for cross-service indexing (theme pages, components, products).
// Publishers: shops, products. Subscriber: ai (indexes for RAG). No service dependencies here.
package events

import "encore.dev/pubsub"

// ThemePageUpdated is published when a theme page is created or updated (shops → ai indexer).
type ThemePageUpdated struct {
	ThemeName string `json:"theme_name"`
	Route     string `json:"route"`
}

// ThemeComponentUpdated is published when a theme component is created or updated (shops → ai indexer).
type ThemeComponentUpdated struct {
	ThemeName    string `json:"theme_name"`
	ComponentKey string `json:"component_key"`
}

// ProductUpdated is published when a product is created or updated (products → ai indexer).
type ProductUpdated struct {
	ProductID string `json:"product_id"`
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
