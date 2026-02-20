package ai

import (
	"context"
	"strings"

	"encore.app/ai/core"
	"encore.app/events"
	"encore.dev/pubsub"
	"encore.dev/rlog"
)

var (
	_ = pubsub.NewSubscription(events.ThemePageUpdatedTopic, "ai-index-theme-page", pubsub.SubscriptionConfig[*events.ThemePageUpdated]{
		Handler: pubsub.MethodHandler((*Service).handleThemePageUpdated),
	})
	_ = pubsub.NewSubscription(events.ThemeComponentUpdatedTopic, "ai-index-theme-component", pubsub.SubscriptionConfig[*events.ThemeComponentUpdated]{
		Handler: pubsub.MethodHandler((*Service).handleThemeComponentUpdated),
	})
	_ = pubsub.NewSubscription(events.ProductUpdatedTopic, "ai-index-product", pubsub.SubscriptionConfig[*events.ProductUpdated]{
		Handler: pubsub.MethodHandler((*Service).handleProductUpdated),
	})
)

func (s *Service) handleThemePageUpdated(ctx context.Context, event *events.ThemePageUpdated) error {
	if event == nil || event.ShopID == "" || event.ThemeID == "" || event.Route == "" {
		return nil
	}
	snippet := strings.TrimSpace(event.Snippet)
	if snippet == "" {
		return nil
	}
	emb, err := core.EmbedTexts(ctx, []string{snippet})
	if err != nil {
		rlog.Error("theme page embed failed", "route", event.Route, "err", err)
		return err
	}
	if len(emb) != 1 {
		return nil
	}
	err = core.IndexThemeChunk(ctx, event.ShopID, event.ThemeID, "page", event.Route, event.Route, snippet, emb[0])
	if err != nil {
		rlog.Error("theme page index failed", "route", event.Route, "err", err)
		return err
	}
	return nil
}

func (s *Service) handleThemeComponentUpdated(ctx context.Context, event *events.ThemeComponentUpdated) error {
	if event == nil || event.ShopID == "" || event.ThemeID == "" || event.ComponentKey == "" {
		return nil
	}
	snippet := strings.TrimSpace(event.Snippet)
	if snippet == "" {
		return nil
	}
	emb, err := core.EmbedTexts(ctx, []string{snippet})
	if err != nil {
		rlog.Error("theme component embed failed", "key", event.ComponentKey, "err", err)
		return err
	}
	if len(emb) != 1 {
		return nil
	}
	err = core.IndexThemeChunk(ctx, event.ShopID, event.ThemeID, "component", event.ComponentKey, event.ComponentKey, snippet, emb[0])
	if err != nil {
		rlog.Error("theme component index failed", "key", event.ComponentKey, "err", err)
		return err
	}
	return nil
}

func (s *Service) handleProductUpdated(ctx context.Context, event *events.ProductUpdated) error {
	if event == nil || event.ShopID == "" || event.ProductID == "" {
		return nil
	}
	snippet := buildProductSnippet(event)
	if snippet == "" {
		return nil
	}
	emb, err := core.EmbedTexts(ctx, []string{snippet})
	if err != nil {
		rlog.Error("product embed failed", "product_id", event.ProductID, "err", err)
		return err
	}
	if len(emb) != 1 {
		return nil
	}
	err = core.IndexProductChunk(ctx, event.ShopID, event.ProductID, snippet, emb[0])
	if err != nil {
		rlog.Error("product index failed", "product_id", event.ProductID, "err", err)
		return err
	}
	return nil
}

func buildProductSnippet(e *events.ProductUpdated) string {
	var b strings.Builder
	if e.Title != "" {
		b.WriteString(e.Title)
	}
	if e.Description != "" {
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(e.Description)
	}
	for _, t := range e.Tags {
		if t != "" {
			if b.Len() > 0 {
				b.WriteString(" ")
			}
			b.WriteString(t)
		}
	}
	if e.Vendor != nil && *e.Vendor != "" {
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(*e.Vendor)
	}
	if e.ProductType != nil && *e.ProductType != "" {
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(*e.ProductType)
	}
	return b.String()
}
