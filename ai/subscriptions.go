package ai

import (
	"context"
	"log"

	"encore.app/events"
	"encore.dev/pubsub"
)

var (
	_ = pubsub.NewSubscription(events.ThemePageUpdatedTopic, "ai-index-theme-page", pubsub.SubscriptionConfig[*events.ThemePageUpdated]{
		Handler: pubsub.MethodHandler((*Service).HandleThemePageUpdated),
	})
	_ = pubsub.NewSubscription(events.ThemeComponentUpdatedTopic, "ai-index-theme-component", pubsub.SubscriptionConfig[*events.ThemeComponentUpdated]{
		Handler: pubsub.MethodHandler((*Service).HandleThemeComponentUpdated),
	})
	_ = pubsub.NewSubscription(events.ProductUpdatedTopic, "ai-index-product", pubsub.SubscriptionConfig[*events.ProductUpdated]{
		Handler: pubsub.MethodHandler((*Service).HandleProductUpdated),
	})
)

// HandleThemePageUpdated indexes the theme page for RAG (idempotent).
func (s *Service) HandleThemePageUpdated(ctx context.Context, event *events.ThemePageUpdated) error {
	if event == nil || event.ThemeName == "" || event.Route == "" {
		return nil
	}
	err := s.ReindexThemePage(ctx, &ReindexThemePageParams{ThemeName: event.ThemeName, Route: event.Route})
	if err != nil {
		log.Printf("[ai] index theme page %q %q: %v", event.ThemeName, event.Route, err)
		return err
	}
	return nil
}

// HandleThemeComponentUpdated indexes the theme component for RAG (idempotent).
func (s *Service) HandleThemeComponentUpdated(ctx context.Context, event *events.ThemeComponentUpdated) error {
	if event == nil || event.ThemeName == "" || event.ComponentKey == "" {
		return nil
	}
	err := s.ReindexThemeComponent(ctx, &ReindexThemeComponentParams{ThemeName: event.ThemeName, ComponentKey: event.ComponentKey})
	if err != nil {
		log.Printf("[ai] index theme component %q %q: %v", event.ThemeName, event.ComponentKey, err)
		return err
	}
	return nil
}

// HandleProductUpdated indexes the product for RAG (idempotent).
// Uses event payload (no auth) so the subscription does not call back into products.
func (s *Service) HandleProductUpdated(ctx context.Context, event *events.ProductUpdated) error {
	if event == nil || event.ProductID == "" || event.ShopID == "" || event.Title == "" {
		return nil
	}
	err := s.IndexProduct(ctx, &IndexProductParams{
		ShopID:      event.ShopID,
		ProductID:   event.ProductID,
		Title:       event.Title,
		Description: event.Description,
		Tags:        event.Tags,
		Vendor:      event.Vendor,
		ProductType: event.ProductType,
	})
	if err != nil {
		log.Printf("[ai] index product %q: %v", event.ProductID, err)
		return err
	}
	return nil
}
