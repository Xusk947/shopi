package shops

import (
	"context"
	"errors"
	"fmt"
	"time"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
)

type Shop struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	LogoURL     *string   `json:"logo_url"`
	ThemeID     *string   `json:"theme_id,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateShopParams struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Slug        string  `json:"slug"`
	LogoURL     *string `json:"logo_url"`
}

type CreateShopResponse struct {
	Shop *Shop `json:"shop"`
}

// CreateShop creates a new shop.
//
//encore:api auth method=POST path=/shops
func (s *Service) CreateShop(ctx context.Context, params *CreateShopParams) (*CreateShopResponse, error) {
	uid, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	shopID, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate shop id")
	}

	var shopSlug string
	if params.Slug != "" {
		shopSlug = slug.Make(params.Slug)
	} else {
		shopSlug = slug.Make(params.Name)
	}

	finalSlug, err := s.ensureUniqueShopSlug(ctx, shopSlug)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to ensure unique slug")
	}

	now := time.Now()
	shop := &Shop{
		ID:          shopID.String(),
		UserID:      string(uid),
		Name:        params.Name,
		Slug:        finalSlug,
		Description: params.Description,
		LogoURL:     params.LogoURL,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO shops (id, user_id, name, slug, description, logo_url, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, shop.ID, shop.UserID, shop.Name, shop.Slug, shop.Description, shop.LogoURL, shop.IsActive, shop.CreatedAt, shop.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to insert shop")
	}

	// Give this shop its own theme (clone of "nike") so edits don't affect other shops.
	clonedThemeID, err := s.CloneThemeForShop(ctx, "nike", shop.ID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to clone theme for shop")
	}
	_, err = s.db.Exec(ctx, `UPDATE shops SET theme_id = $2, updated_at = $3 WHERE id = $1`, shop.ID, clonedThemeID, now)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to set shop theme")
	}
	shop.ThemeID = &clonedThemeID

	theme := s.themeWithDefaults(shop.ID)
	theme.CreatedAt = now
	theme.UpdatedAt = now
	_, err = s.db.Exec(ctx, `
		INSERT INTO shop_themes (
			shop_id, primary_color, background_color, accent_color, text_color, text_muted_color,
			font_heading, font_body, header_style, border_radius, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $11)
	`, theme.ShopID, theme.PrimaryColor, theme.BackgroundColor, theme.AccentColor, theme.TextColor,
		theme.TextMutedColor, theme.FontHeading, theme.FontBody, theme.HeaderStyle, theme.BorderRadius, now)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to insert default theme")
	}

	return &CreateShopResponse{Shop: shop}, nil
}

// GetShop retrieves a shop by ID.
//
//encore:api public method=GET path=/shops/:shopID
func (s *Service) GetShop(ctx context.Context, shopID string) (*Shop, error) {
	var shop Shop
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, name, slug, description, logo_url, theme_id, is_active, created_at, updated_at
		FROM shops
		WHERE id = $1
	`, shopID).Scan(&shop.ID, &shop.UserID, &shop.Name, &shop.Slug, &shop.Description, &shop.LogoURL, &shop.ThemeID, &shop.IsActive, &shop.CreatedAt, &shop.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "shop not found")
	}

	return &shop, nil
}

// UpdateShopParams are optional fields for updating a shop. Only non-nil fields are updated.
type UpdateShopParams struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	LogoURL     *string `json:"logo_url,omitempty"`
}

// UpdateShop updates a shop's name, description, or logo. Caller must own the shop.
//
//encore:api auth method=PUT path=/shops/:shopID
func (s *Service) UpdateShop(ctx context.Context, shopID string, params *UpdateShopParams) (*Shop, error) {
	uid, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var shopUserID string
	err := s.db.QueryRow(ctx, `SELECT user_id FROM shops WHERE id = $1`, shopID).Scan(&shopUserID)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return nil, &errs.Error{Code: errs.NotFound, Message: "shop not found"}
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get shop")
	}
	if shopUserID != string(uid) {
		return nil, &errs.Error{Code: errs.PermissionDenied, Message: "not the shop owner"}
	}

	shop, err := s.GetShop(ctx, shopID)
	if err != nil {
		return nil, err
	}

	if params.Name != nil {
		shop.Name = *params.Name
	}
	if params.Description != nil {
		shop.Description = params.Description
	}
	if params.LogoURL != nil {
		shop.LogoURL = params.LogoURL
	}
	shop.UpdatedAt = time.Now()

	_, err = s.db.Exec(ctx, `
		UPDATE shops SET name = $2, description = $3, logo_url = $4, updated_at = $5 WHERE id = $1
	`, shop.ID, shop.Name, shop.Description, shop.LogoURL, shop.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update shop")
	}

	return shop, nil
}

func (s *Service) ensureUniqueShopSlug(ctx context.Context, baseSlug string) (string, error) {
	// First try the base slug
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shops WHERE slug = $1)`, baseSlug).Scan(&exists)
	if err != nil {
		return "", err
	}

	if !exists {
		return baseSlug, nil
	}

	// If exists, append incremental number
	for i := 1; i < 100; i++ {
		newSlug := fmt.Sprintf("%s-%d", baseSlug, i)
		err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shops WHERE slug = $1)`, newSlug).Scan(&exists)
		if err != nil {
			return "", err
		}
		if !exists {
			return newSlug, nil
		}
	}

	// Fallback to random suffix
	return fmt.Sprintf("%s-%s", baseSlug, uuid.New().String()[:8]), nil
}

type ListUserShopsResponse struct {
	Shops []Shop `json:"shops"`
}

// ListUserShops lists all shops owned by the authenticated user.
//
//encore:api auth method=GET path=/user/shops
func (s *Service) ListUserShops(ctx context.Context) (*ListUserShopsResponse, error) {
	uid, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, user_id, name, slug, description, logo_url, theme_id, is_active, created_at, updated_at
		FROM shops
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, uid)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list user shops")
	}
	defer rows.Close()

	var shops []Shop
	for rows.Next() {
		var shop Shop
		if err := rows.Scan(&shop.ID, &shop.UserID, &shop.Name, &shop.Slug, &shop.Description, &shop.LogoURL, &shop.ThemeID, &shop.IsActive, &shop.CreatedAt, &shop.UpdatedAt); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan shop")
		}
		shops = append(shops, shop)
	}

	return &ListUserShopsResponse{Shops: shops}, nil
}

// ThemeRenderErrorResponse is the last theme render/preview error (used by the design assistant).
type ThemeRenderErrorResponse struct {
	Message *string `json:"message,omitempty"`
}

// ReportThemeRenderError stores the last theme preview/render error for the shop so the design AI can see and fix it. Call from the dashboard when the theme iframe reports an error.
//
//encore:api auth method=POST path=/shops/:shopID/theme-render-error
func (s *Service) ReportThemeRenderError(ctx context.Context, shopID string, params *ReportThemeRenderErrorParams) error {
	uid, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	var shopUserID string
	if err := s.db.QueryRow(ctx, `SELECT user_id FROM shops WHERE id = $1`, shopID).Scan(&shopUserID); err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return &errs.Error{Code: errs.NotFound, Message: "shop not found"}
		}
		return errs.WrapCode(err, errs.Internal, "failed to get shop")
	}
	if shopUserID != string(uid) {
		return &errs.Error{Code: errs.PermissionDenied, Message: "not the shop owner"}
	}
	msg := ""
	if params != nil && params.Message != "" {
		msg = params.Message
	}
	_, err := s.db.Exec(ctx, `UPDATE shops SET last_theme_error = $2, updated_at = NOW() WHERE id = $1`, shopID, msg)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to save theme render error")
	}
	return nil
}

// ReportThemeRenderErrorParams -  body for reporting a theme render error.
type ReportThemeRenderErrorParams struct {
	Message string `json:"message"`
}

// GetThemeRenderError returns the last theme render error for the shop (if any). Used by the design-theme flow so the AI can fix it.
//
//encore:api public method=GET path=/shops/:shopID/theme-render-error
func (s *Service) GetThemeRenderError(ctx context.Context, shopID string) (*ThemeRenderErrorResponse, error) {
	var msg *string
	err := s.db.QueryRow(ctx, `SELECT last_theme_error FROM shops WHERE id = $1`, shopID).Scan(&msg)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return nil, &errs.Error{Code: errs.NotFound, Message: "shop not found"}
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get theme render error")
	}
	if msg != nil && *msg == "" {
		msg = nil
	}
	return &ThemeRenderErrorResponse{Message: msg}, nil
}
