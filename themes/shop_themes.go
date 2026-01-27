package themes

import (
	"context"
	"time"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

type AssignThemeToShopParams struct {
	ShopID  string `json:"shop_id"`
	ThemeID string `json:"theme_id"`
}

//encore:api auth method=POST path=/shop-themes
func (s *Service) AssignThemeToShop(ctx context.Context, params *AssignThemeToShopParams) (*ShopTheme, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var themeExists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM themes WHERE id = $1)`, params.ThemeID).Scan(&themeExists)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to check theme existence")
	}
	if !themeExists {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme not found"}
	}

	shopThemeID := uuid.New().String()

	shopTheme := &ShopTheme{
		ID:        shopThemeID,
		ShopID:    params.ShopID,
		ThemeID:   params.ThemeID,
		IsActive:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO shop_themes (id, shop_id, theme_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (shop_id, theme_id) DO UPDATE 
		SET updated_at = EXCLUDED.updated_at
		RETURNING id
	`, shopTheme.ID, shopTheme.ShopID, shopTheme.ThemeID, shopTheme.IsActive, shopTheme.CreatedAt, shopTheme.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to assign theme to shop")
	}

	return shopTheme, nil
}

type ActivateThemeParams struct {
	ShopID  string `json:"shop_id"`
	ThemeID string `json:"theme_id"`
}

//encore:api auth method=POST path=/shop-themes/activate
func (s *Service) ActivateTheme(ctx context.Context, params *ActivateThemeParams) (*ShopTheme, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	_, err = tx.Exec(ctx, `
		UPDATE shop_themes 
		SET is_active = false, updated_at = NOW()
		WHERE shop_id = $1 AND is_active = true
	`, params.ShopID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to deactivate current theme")
	}

	now := time.Now()
	var shopTheme ShopTheme
	err = tx.QueryRow(ctx, `
		UPDATE shop_themes 
		SET is_active = true, activated_at = $3, updated_at = $3
		WHERE shop_id = $1 AND theme_id = $2
		RETURNING id, shop_id, theme_id, is_active, activated_at, created_at, updated_at
	`, params.ShopID, params.ThemeID, now).Scan(
		&shopTheme.ID, &shopTheme.ShopID, &shopTheme.ThemeID, &shopTheme.IsActive,
		&shopTheme.ActivatedAt, &shopTheme.CreatedAt, &shopTheme.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme not assigned to shop"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to activate theme")
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	return &shopTheme, nil
}

//encore:api public method=GET path=/shop-themes/:shopID/active
func (s *Service) GetActiveTheme(ctx context.Context, shopID string) (*ShopTheme, error) {
	var shopTheme ShopTheme
	err := s.db.QueryRow(ctx, `
		SELECT id, shop_id, theme_id, is_active, activated_at, created_at, updated_at
		FROM shop_themes
		WHERE shop_id = $1 AND is_active = true
	`, shopID).Scan(
		&shopTheme.ID, &shopTheme.ShopID, &shopTheme.ThemeID, &shopTheme.IsActive,
		&shopTheme.ActivatedAt, &shopTheme.CreatedAt, &shopTheme.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "no active theme found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query active theme")
	}

	return &shopTheme, nil
}

type ListShopThemesResponse struct {
	Themes []ShopTheme `json:"themes"`
}

//encore:api public method=GET path=/shop-themes/:shopID
func (s *Service) ListShopThemes(ctx context.Context, shopID string) (*ListShopThemesResponse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, shop_id, theme_id, is_active, activated_at, created_at, updated_at
		FROM shop_themes
		WHERE shop_id = $1
		ORDER BY is_active DESC, updated_at DESC
	`, shopID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query shop themes")
	}
	defer rows.Close()

	var themes []ShopTheme
	for rows.Next() {
		var theme ShopTheme
		err := rows.Scan(
			&theme.ID, &theme.ShopID, &theme.ThemeID, &theme.IsActive,
			&theme.ActivatedAt, &theme.CreatedAt, &theme.UpdatedAt,
		)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan shop theme")
		}
		themes = append(themes, theme)
	}

	return &ListShopThemesResponse{Themes: themes}, nil
}

//encore:api auth method=DELETE path=/shop-themes/:shopID/:themeID
func (s *Service) RemoveThemeFromShop(ctx context.Context, shopID string, themeID string) error {
	_, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var isActive bool
	err := s.db.QueryRow(ctx, `SELECT is_active FROM shop_themes WHERE shop_id = $1 AND theme_id = $2`, shopID, themeID).Scan(&isActive)
	if err == sqldb.ErrNoRows {
		return &errs.Error{Code: errs.NotFound, Message: "theme not assigned to shop"}
	} else if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to check theme status")
	}

	if isActive {
		return &errs.Error{Code: errs.FailedPrecondition, Message: "cannot remove active theme"}
	}

	result, err := s.db.Exec(ctx, `
		DELETE FROM shop_themes 
		WHERE shop_id = $1 AND theme_id = $2
	`, shopID, themeID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to remove theme from shop")
	}

	if result.RowsAffected() == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "theme not assigned to shop"}
	}

	return nil
}

type GetFullThemeResponse struct {
	Theme      *Theme             `json:"theme"`
	Globals    *ThemeGlobals      `json:"globals"`
	Components []ThemeComponent   `json:"components"`
}

//encore:api public method=GET path=/shop-themes/:shopID/full
func (s *Service) GetShopFullTheme(ctx context.Context, shopID string) (*GetFullThemeResponse, error) {
	shopTheme, err := s.GetActiveTheme(ctx, shopID)
	if err != nil {
		return nil, err
	}

	theme, err := s.GetTheme(ctx, shopTheme.ThemeID)
	if err != nil {
		return nil, err
	}

	globals, err := s.GetThemeGlobals(ctx, shopTheme.ThemeID)
	if err != nil {
		return nil, err
	}

	componentsResp, err := s.ListComponents(ctx, shopTheme.ThemeID)
	if err != nil {
		return nil, err
	}

	return &GetFullThemeResponse{
		Theme:      theme,
		Globals:    globals,
		Components: componentsResp.Components,
	}, nil
}
