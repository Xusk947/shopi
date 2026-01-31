package themes

import (
	"context"
	"time"

	"encore.app/themes/models"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

type AssignThemeToShopParams struct {
	ShopID  string `json:"shop_id"`
	ThemeID string `json:"theme_id"`
}

//encore:api auth method=POST path=/shop-themes/assign
func (s *Service) AssignThemeToShop(ctx context.Context, params *AssignThemeToShopParams) (*models.ShopTheme, error) {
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

	// Create shop theme record
	shopThemeID := uuid.New().String()
	now := time.Now()
	shopTheme := &models.ShopTheme{
		ID:        shopThemeID,
		ShopID:    params.ShopID,
		ThemeID:   params.ThemeID,
		IsActive:  false, // Just assigned, not necessarily active
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO shop_themes (id, shop_id, theme_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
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
func (s *Service) ActivateTheme(ctx context.Context, params *ActivateThemeParams) (*models.ShopTheme, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, errs.WrapCode(nil, errs.Unauthenticated, "authentication required")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	// 1. Deactivate current active theme for the shop
	_, err = tx.Exec(ctx, `
		UPDATE shop_themes
		SET is_active = false, updated_at = NOW()
		WHERE shop_id = $1 AND is_active = true
	`, params.ShopID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to deactivate current theme")
	}

	// 2. Activate new theme
	now := time.Now()
	_, err = tx.Exec(ctx, `
		UPDATE shop_themes
		SET is_active = true, activated_at = $1, updated_at = $1
		WHERE shop_id = $2 AND theme_id = $3
	`, now, params.ShopID, params.ThemeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to activate theme")
	}

	// 3. Return the updated record
	var shopTheme models.ShopTheme
	err = tx.QueryRow(ctx, `
		SELECT id, shop_id, theme_id, is_active, activated_at, created_at, updated_at
		FROM shop_themes
		WHERE shop_id = $1 AND theme_id = $2
	`, params.ShopID, params.ThemeID).Scan(
		&shopTheme.ID, &shopTheme.ShopID, &shopTheme.ThemeID, &shopTheme.IsActive, &shopTheme.ActivatedAt, &shopTheme.CreatedAt, &shopTheme.UpdatedAt,
	)
	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme not assigned to shop"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to retrieve activated theme")
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	return &shopTheme, nil
}

//encore:api public method=GET path=/shop-themes/s/:shopID/active
func (s *Service) GetActiveShopTheme(ctx context.Context, shopID string) (*models.ShopTheme, error) {
	var shopTheme models.ShopTheme
	err := s.db.QueryRow(ctx, `
		SELECT id, shop_id, theme_id, is_active, created_at, updated_at
		FROM shop_themes
		WHERE shop_id = $1 AND is_active = true
	`, shopID).Scan(
		&shopTheme.ID, &shopTheme.ShopID, &shopTheme.ThemeID, &shopTheme.IsActive, &shopTheme.CreatedAt, &shopTheme.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "active shop theme not found")
	}
	return &shopTheme, nil
}

type ListShopThemesResponse struct {
	Themes []models.ShopTheme `json:"themes"`
}

//encore:api public method=GET path=/shop-themes/s/:shopID/list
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

	var themesList []models.ShopTheme
	for rows.Next() {
		var shopTheme models.ShopTheme
		if err := rows.Scan(
			&shopTheme.ID, &shopTheme.ShopID, &shopTheme.ThemeID, &shopTheme.IsActive, &shopTheme.ActivatedAt, &shopTheme.CreatedAt, &shopTheme.UpdatedAt,
		); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan shop theme")
		}
		themesList = append(themesList, shopTheme)
	}

	return &ListShopThemesResponse{Themes: themesList}, nil
}

//encore:api auth method=DELETE path=/shop-themes/s/:shopID/t/:themeID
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
	Theme      *models.Theme           `json:"theme"`
	Globals    *models.ThemeGlobals    `json:"globals"`
	Components []models.ThemeComponent `json:"components"`
}

//encore:api public method=GET path=/shop-themes/s/:shopID/full
func (s *Service) GetShopFullTheme(ctx context.Context, shopID string) (*GetFullThemeResponse, error) {
	shopTheme, err := s.GetActiveShopTheme(ctx, shopID)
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

type GetOrCreateShopThemeResponse struct {
	ShopTheme *models.ShopTheme    `json:"shop_theme"`
	Theme     *models.Theme        `json:"theme"`
	Globals   *models.ThemeGlobals `json:"globals"`
}

//encore:api auth method=POST path=/shop-themes/s/:shopID/get-or-create
func (s *Service) GetOrCreateShopTheme(ctx context.Context, shopID string) (*GetOrCreateShopThemeResponse, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	// 1. Try to find active theme for the shop
	activeTheme, err := s.GetActiveShopTheme(ctx, shopID)
	if err == nil {
		theme, err := s.GetTheme(ctx, activeTheme.ThemeID)
		if err != nil {
			return nil, err
		}
		globals, err := s.GetThemeGlobals(ctx, activeTheme.ThemeID)
		if err != nil {
			return nil, err
		}
		return &GetOrCreateShopThemeResponse{ShopTheme: activeTheme, Theme: theme, Globals: globals}, nil
	}

	// 2. If no active theme, try to find any theme assigned to the shop
	listResp, err := s.ListShopThemes(ctx, shopID)
	if err == nil && len(listResp.Themes) > 0 {
		activated, err := s.ActivateTheme(ctx, &ActivateThemeParams{ShopID: shopID, ThemeID: listResp.Themes[0].ThemeID})
		if err != nil {
			return nil, err
		}
		theme, err := s.GetTheme(ctx, activated.ThemeID)
		if err != nil {
			return nil, err
		}
		globals, err := s.GetThemeGlobals(ctx, activated.ThemeID)
		if err != nil {
			return nil, err
		}
		return &GetOrCreateShopThemeResponse{ShopTheme: activated, Theme: theme, Globals: globals}, nil
	}

	// 3. Create default theme using the new helper
	shopTheme, theme, globals, err := s.createDefaultShopTheme(ctx, shopID)
	if err != nil {
		return nil, err
	}

	// Seed default pages
	if err := s.seedShopPages(ctx, theme.ID); err != nil {
		return nil, err
	}

	return &GetOrCreateShopThemeResponse{ShopTheme: shopTheme, Theme: theme, Globals: globals}, nil
}

//encore:api auth method=PATCH path=/shop-themes/s/:shopID/active/globals
func (s *Service) UpdateActiveThemeGlobals(ctx context.Context, shopID string, params *UpdateThemeGlobalsParams) (*models.ThemeGlobals, error) {
	activeTheme, err := s.GetActiveShopTheme(ctx, shopID)
	if err != nil {
		return nil, err
	}
	return s.UpdateThemeGlobals(ctx, activeTheme.ThemeID, params)
}

//encore:api public method=GET path=/shop-themes/s/:shopID/active/full
func (s *Service) GetActiveFullTheme(ctx context.Context, shopID string) (*GetFullThemeResponse, error) {
	return s.GetShopFullTheme(ctx, shopID)
}
