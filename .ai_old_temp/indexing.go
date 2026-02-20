package ai

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"encore.app/products"
	"encore.app/shops"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"github.com/google/uuid"
)

const maxSnippetChars = 2000

// IndexThemePageParams is the input for indexing a theme page (for RAG).
type IndexThemePageParams struct {
	ShopID   string `json:"shop_id"`
	ThemeID  string `json:"theme_id"`
	PageID   string `json:"page_id"`
	Route    string `json:"route"`
	Name     string `json:"name,omitempty"`
	MdxBody  string `json:"mdx_body"`
}

// IndexThemePage embeds the page content and upserts into theme_chunks.
// Call from shops after creating/updating a theme page. Errors are returned but should not fail the main flow.
//
//encore:api private
func (s *Service) IndexThemePage(ctx context.Context, params *IndexThemePageParams) error {
	if params == nil || params.ShopID == "" || params.ThemeID == "" || params.PageID == "" || params.Route == "" {
		return nil
	}
	body := truncate(params.MdxBody, maxSnippetChars)
	snippet := fmt.Sprintf("Route: %s\nName: %s\nContent:\n%s", params.Route, params.Name, body)
	return s.upsertThemeChunk(ctx, params.ShopID, params.ThemeID, "page", params.PageID, params.Route, snippet)
}

// IndexThemeComponentParams is the input for indexing a theme component (for RAG).
type IndexThemeComponentParams struct {
	ShopID        string `json:"shop_id"`
	ThemeID       string `json:"theme_id"`
	ComponentID   string `json:"component_id"`
	ComponentKey  string `json:"component_key"`
	MdxBody       string `json:"mdx_body"`
}

// IndexThemeComponent embeds the component content and upserts into theme_chunks.
// Call from shops after creating/updating a theme component.
//
//encore:api private
func (s *Service) IndexThemeComponent(ctx context.Context, params *IndexThemeComponentParams) error {
	if params == nil || params.ShopID == "" || params.ThemeID == "" || params.ComponentID == "" || params.ComponentKey == "" {
		return nil
	}
	body := truncate(params.MdxBody, maxSnippetChars)
	snippet := fmt.Sprintf("Component: %s\nContent:\n%s", params.ComponentKey, body)
	return s.upsertThemeChunk(ctx, params.ShopID, params.ThemeID, "component", params.ComponentID, params.ComponentKey, snippet)
}

func (s *Service) upsertThemeChunk(ctx context.Context, shopID, themeID, sourceType, sourceID, routeOrKey, snippet string) error {
	embeddings, err := CallEmbedder(ctx, []string{snippet}, nil)
	if err != nil || len(embeddings) != 1 || len(embeddings[0]) != embeddingDim {
		return err
	}
	vecStr := formatVectorForPG(embeddings[0])
	_, err = s.db.Exec(ctx, `
		DELETE FROM theme_chunks WHERE shop_id = $1 AND source_type = $2 AND source_id = $3
	`, shopID, sourceType, sourceID)
	if err != nil {
		return err
	}
	id := uuid.New().String()
	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_chunks (id, shop_id, theme_id, source_type, source_id, route_or_key, snippet, embedding, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::vector(768), NOW())
	`, id, shopID, themeID, sourceType, sourceID, routeOrKey, snippet, vecStr)
	return err
}

// IndexProductParams is the input for indexing a product (for RAG).
type IndexProductParams struct {
	ShopID      string   `json:"shop_id"`
	ProductID   string   `json:"product_id"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Vendor      *string  `json:"vendor,omitempty"`
	ProductType *string  `json:"product_type,omitempty"`
}

// IndexProduct embeds the product text (title + description + attributes) and upserts into product_chunks.
// Call from products after creating/updating a product.
//
//encore:api private
func (s *Service) IndexProduct(ctx context.Context, params *IndexProductParams) error {
	if params == nil || params.ShopID == "" || params.ProductID == "" || params.Title == "" {
		return nil
	}
	parts := []string{params.Title}
	if params.Description != "" {
		parts = append(parts, truncate(params.Description, maxSnippetChars))
	}
	if len(params.Tags) > 0 {
		parts = append(parts, "Tags: "+strings.Join(params.Tags, ", "))
	}
	if params.Vendor != nil && *params.Vendor != "" {
		parts = append(parts, "Vendor: "+*params.Vendor)
	}
	if params.ProductType != nil && *params.ProductType != "" {
		parts = append(parts, "Type: "+*params.ProductType)
	}
	snippet := strings.Join(parts, "\n")
	snippet = truncate(snippet, maxSnippetChars*2)
	embeddings, err := CallEmbedder(ctx, []string{snippet}, nil)
	if err != nil || len(embeddings) != 1 || len(embeddings[0]) != embeddingDim {
		return err
	}
	vecStr := formatVectorForPG(embeddings[0])
	_, err = s.db.Exec(ctx, `DELETE FROM product_chunks WHERE shop_id = $1 AND product_id = $2`, params.ShopID, params.ProductID)
	if err != nil {
		return err
	}
	id := uuid.New().String()
	_, err = s.db.Exec(ctx, `
		INSERT INTO product_chunks (id, shop_id, product_id, snippet, embedding, created_at)
		VALUES ($1, $2, $3, $4, $5::vector(768), NOW())
	`, id, params.ShopID, params.ProductID, snippet, vecStr)
	return err
}

// ReindexThemePageParams is the input for ReindexThemePage.
type ReindexThemePageParams struct {
	ThemeName string `json:"theme_name"`
	Route     string `json:"route"`
}

// ReindexThemePage fetches the theme page from shops and indexes it for all shops using that theme.
// Call after creating or updating a theme page (e.g. from the dashboard).
//
//encore:api auth method=POST path=/ai/reindex-theme-page
func (s *Service) ReindexThemePage(ctx context.Context, params *ReindexThemePageParams) error {
	if _, ok := auth.UserID(); !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "authentication required"}
	}
	if params == nil || params.ThemeName == "" || params.Route == "" {
		return &errs.Error{Code: errs.InvalidArgument, Message: "theme_name and route required"}
	}
	full, err := shops.GetThemeFull(ctx, params.ThemeName)
	if err != nil {
		return errs.WrapCode(err, errs.NotFound, "theme not found")
	}
	var page *shops.ThemePage
	for i := range full.Pages {
		if full.Pages[i].Route == params.Route {
			page = &full.Pages[i]
			break
		}
	}
	if page == nil {
		return &errs.Error{Code: errs.NotFound, Message: "theme page not found"}
	}
	resp, err := shops.GetShopIDsByThemeID(ctx, &shops.GetShopIDsByThemeIDParams{ThemeID: full.Theme.ID})
	if err != nil || resp == nil || len(resp.ShopIDs) == 0 {
		return nil
	}
	name := ""
	if page.Name != nil {
		name = *page.Name
	}
	for _, shopID := range resp.ShopIDs {
		_ = s.IndexThemePage(ctx, &IndexThemePageParams{
			ShopID:  shopID,
			ThemeID: full.Theme.ID,
			PageID:  page.ID,
			Route:   page.Route,
			Name:    name,
			MdxBody:  page.MdxBody,
		})
	}
	return nil
}

// ReindexThemeComponentParams is the input for ReindexThemeComponent.
type ReindexThemeComponentParams struct {
	ThemeName   string `json:"theme_name"`
	ComponentKey string `json:"component_key"`
}

// ReindexThemeComponent fetches the theme component from shops and indexes it for all shops using that theme.
//
//encore:api auth method=POST path=/ai/reindex-theme-component
func (s *Service) ReindexThemeComponent(ctx context.Context, params *ReindexThemeComponentParams) error {
	if _, ok := auth.UserID(); !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "authentication required"}
	}
	if params == nil || params.ThemeName == "" || params.ComponentKey == "" {
		return &errs.Error{Code: errs.InvalidArgument, Message: "theme_name and component_key required"}
	}
	full, err := shops.GetThemeFull(ctx, params.ThemeName)
	if err != nil {
		return errs.WrapCode(err, errs.NotFound, "theme not found")
	}
	var comp *shops.ThemeComponent
	for i := range full.Components {
		if full.Components[i].ComponentKey == params.ComponentKey {
			comp = &full.Components[i]
			break
		}
	}
	if comp == nil {
		return &errs.Error{Code: errs.NotFound, Message: "theme component not found"}
	}
	resp, err := shops.GetShopIDsByThemeID(ctx, &shops.GetShopIDsByThemeIDParams{ThemeID: full.Theme.ID})
	if err != nil || resp == nil || len(resp.ShopIDs) == 0 {
		return nil
	}
	for _, shopID := range resp.ShopIDs {
		_ = s.IndexThemeComponent(ctx, &IndexThemeComponentParams{
			ShopID:       shopID,
			ThemeID:      full.Theme.ID,
			ComponentID:  comp.ID,
			ComponentKey: comp.ComponentKey,
			MdxBody:      comp.MdxBody,
		})
	}
	return nil
}

// ReindexProductParams is the input for ReindexProduct.
type ReindexProductParams struct {
	ProductID string `json:"product_id"`
}

// ReindexProduct fetches the product from the products service and (re)indexes it for RAG.
// Call after creating or updating a product (e.g. from the dashboard) to avoid import cycles.
//
//encore:api auth method=POST path=/ai/reindex-product
func (s *Service) ReindexProduct(ctx context.Context, params *ReindexProductParams) error {
	if _, ok := auth.UserID(); !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "authentication required"}
	}
	if params == nil || params.ProductID == "" {
		return &errs.Error{Code: errs.InvalidArgument, Message: "product_id required"}
	}
	p, err := products.GetProduct(ctx, params.ProductID)
	if err != nil {
		return errs.WrapCode(err, errs.NotFound, "product not found")
	}
	desc := ""
	if p.Description != nil {
		desc = *p.Description
	}
	return s.IndexProduct(ctx, &IndexProductParams{
		ShopID:      p.ShopID,
		ProductID:   p.ID,
		Title:       p.Title,
		Description: desc,
		Tags:        p.Tags,
		Vendor:      p.Vendor,
		ProductType: p.ProductType,
	})
}

func truncate(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return s
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	n := 0
	for i := range s {
		n++
		if n > maxRunes {
			return s[:i]
		}
	}
	return s
}
