package shops

import (
	"context"
	"time"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
)

// Theme holds storefront theme (Nike-style: dark header, light content, minimal).
// Frontend maps these to CSS variables.
type Theme struct {
	ShopID         string    `json:"shop_id"`
	PrimaryColor   string    `json:"primary_color"`
	BackgroundColor string   `json:"background_color"`
	AccentColor   string    `json:"accent_color"`
	TextColor     string    `json:"text_color"`
	TextMutedColor string   `json:"text_muted_color"`
	FontHeading   string    `json:"font_heading"`
	FontBody      string    `json:"font_body"`
	HeaderStyle   string    `json:"header_style"`
	BorderRadius  string    `json:"border_radius"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Default theme values (Nike-like: black header, white content, clean sans-serif).
var defaultTheme = Theme{
	PrimaryColor:    "#111111",
	BackgroundColor: "#ffffff",
	AccentColor:     "#757575",
	TextColor:       "#111111",
	TextMutedColor:  "#757575",
	FontHeading:     "Helvetica Neue, Arial, sans-serif",
	FontBody:        "Helvetica Neue, Arial, sans-serif",
	HeaderStyle:     "nike",
	BorderRadius:    "0",
}

// GetTheme returns the theme for a shop. If none is stored, returns Nike-like defaults.
//
//encore:api public method=GET path=/shops/:shopID/theme
func (s *Service) GetTheme(ctx context.Context, shopID string) (*Theme, error) {
	if _, err := s.GetShop(ctx, shopID); err != nil {
		return nil, err
	}

	var t Theme
	err := s.db.QueryRow(ctx, `
		SELECT shop_id, primary_color, background_color, accent_color, text_color, text_muted_color,
		       font_heading, font_body, header_style, border_radius, created_at, updated_at
		FROM shop_themes
		WHERE shop_id = $1
	`, shopID).Scan(
		&t.ShopID, &t.PrimaryColor, &t.BackgroundColor, &t.AccentColor,
		&t.TextColor, &t.TextMutedColor, &t.FontHeading, &t.FontBody,
		&t.HeaderStyle, &t.BorderRadius, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if err == errNoRows {
			return s.themeWithDefaults(shopID), nil
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get theme")
	}
	return &t, nil
}

type UpdateThemeParams struct {
	PrimaryColor    *string `json:"primary_color,omitempty"`
	BackgroundColor *string `json:"background_color,omitempty"`
	AccentColor     *string `json:"accent_color,omitempty"`
	TextColor       *string `json:"text_color,omitempty"`
	TextMutedColor  *string `json:"text_muted_color,omitempty"`
	FontHeading     *string `json:"font_heading,omitempty"`
	FontBody        *string `json:"font_body,omitempty"`
	HeaderStyle     *string `json:"header_style,omitempty"`
	BorderRadius    *string `json:"border_radius,omitempty"`
}

// UpdateTheme updates the storefront theme for a shop. Caller must own the shop.
//
//encore:api auth method=PUT path=/shops/:shopID/theme
func (s *Service) UpdateTheme(ctx context.Context, shopID string, params *UpdateThemeParams) (*Theme, error) {
	uid, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var shopUserID string
	err := s.db.QueryRow(ctx, `SELECT user_id FROM shops WHERE id = $1`, shopID).Scan(&shopUserID)
	if err != nil {
		if err == errNoRows {
			return nil, errs.NotFound
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get shop")
	}
	if shopUserID != string(uid) {
		return nil, &errs.Error{Code: errs.PermissionDenied, Message: "not the shop owner"}
	}

	now := time.Now()
	_, err = s.db.Exec(ctx, `
		INSERT INTO shop_themes (
			shop_id, primary_color, background_color, accent_color, text_color, text_muted_color,
			font_heading, font_body, header_style, border_radius, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $11)
		ON CONFLICT (shop_id) DO UPDATE SET
			primary_color    = COALESCE($2, shop_themes.primary_color),
			background_color = COALESCE($3, shop_themes.background_color),
			accent_color     = COALESCE($4, shop_themes.accent_color),
			text_color       = COALESCE($5, shop_themes.text_color),
			text_muted_color = COALESCE($6, shop_themes.text_muted_color),
			font_heading     = COALESCE($7, shop_themes.font_heading),
			font_body        = COALESCE($8, shop_themes.font_body),
			header_style     = COALESCE($9, shop_themes.header_style),
			border_radius    = COALESCE($10, shop_themes.border_radius),
			updated_at       = $11
	`, shopID,
		ptrOr(params.PrimaryColor, defaultTheme.PrimaryColor),
		ptrOr(params.BackgroundColor, defaultTheme.BackgroundColor),
		ptrOr(params.AccentColor, defaultTheme.AccentColor),
		ptrOr(params.TextColor, defaultTheme.TextColor),
		ptrOr(params.TextMutedColor, defaultTheme.TextMutedColor),
		ptrOr(params.FontHeading, defaultTheme.FontHeading),
		ptrOr(params.FontBody, defaultTheme.FontBody),
		ptrOr(params.HeaderStyle, defaultTheme.HeaderStyle),
		ptrOr(params.BorderRadius, defaultTheme.BorderRadius),
		now,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update theme")
	}

	return s.GetTheme(ctx, shopID)
}

func (s *Service) themeWithDefaults(shopID string) *Theme {
	t := defaultTheme
	t.ShopID = shopID
	return &t
}

func ptrOr[T any](p *T, fallback T) T {
	if p != nil {
		return *p
	}
	return fallback
}
