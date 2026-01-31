package themes

import (
	"context"
	"time"

	"encore.app/themes/models"
	"encore.app/themes/utils"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

type CreateThemeParams struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Version     string  `json:"version"`
}

type CreateThemeResponse struct {
	Theme   *models.Theme        `json:"theme"`
	Globals *models.ThemeGlobals `json:"globals"`
}

//encore:api auth method=POST path=/themes
func (s *Service) CreateTheme(ctx context.Context, params *CreateThemeParams) (*CreateThemeResponse, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	themeID := uuid.New().String()
	now := time.Now()
	theme := &models.Theme{
		ID:          themeID,
		Name:        params.Name,
		Description: params.Description,
		Version:     params.Version,
		IsPublished: false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO themes (id, name, description, version, is_published, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, theme.ID, theme.Name, theme.Description, theme.Version, theme.IsPublished, theme.CreatedAt, theme.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to create theme")
	}

	globals, err := s.createThemeGlobals(ctx, themeID)
	if err != nil {
		return nil, err
	}

	if err := s.SeedDefaultTheme(ctx, themeID); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to seed default theme components")
	}

	return &CreateThemeResponse{
		Theme:   theme,
		Globals: globals,
	}, nil
}

//encore:api public method=GET path=/themes/:themeID
func (s *Service) GetTheme(ctx context.Context, themeID string) (*models.Theme, error) {
	var theme models.Theme
	err := s.db.QueryRow(ctx, `
		SELECT id, name, description, version, is_published, created_at, updated_at
		FROM themes
		WHERE id = $1
	`, themeID).Scan(
		&theme.ID, &theme.Name, &theme.Description, &theme.Version, &theme.IsPublished, &theme.CreatedAt, &theme.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "theme not found")
	}
	return &theme, nil
}

type ListThemesResponse struct {
	Themes []*models.Theme `json:"themes"`
}

//encore:api public method=GET path=/themes
func (s *Service) ListThemes(ctx context.Context) (*ListThemesResponse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, name, description, version, is_published, created_at, updated_at
		FROM themes
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list themes")
	}
	defer rows.Close()

	themesList := []*models.Theme{}
	for rows.Next() {
		var theme models.Theme
		if err := rows.Scan(
			&theme.ID, &theme.Name, &theme.Description, &theme.Version, &theme.IsPublished, &theme.CreatedAt, &theme.UpdatedAt,
		); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan theme")
		}
		themesList = append(themesList, &theme)
	}

	return &ListThemesResponse{Themes: themesList}, nil
}

type UpdateThemeParams struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Version     *string `json:"version"`
	IsPublished *bool   `json:"is_published"`
}

//encore:api auth method=PATCH path=/themes/:themeID
func (s *Service) UpdateTheme(ctx context.Context, themeID string, params *UpdateThemeParams) (*models.Theme, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	// Existence check can be skipped if we just check RowsAffected, but typically we want tailored error messages
	// Let's optimize by just doing the Update and checking result, but strictly following legacy logic:

	query := `UPDATE themes SET updated_at = NOW()`
	args := []interface{}{themeID}
	argIdx := 5

	if params.Name != nil {
		query += `, name = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.Name)
		argIdx++
	}
	if params.Description != nil {
		query += `, description = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.Description)
		argIdx++
	}
	if params.Version != nil {
		query += `, version = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.Version)
		argIdx++
	}
	if params.IsPublished != nil {
		query += `, is_published = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.IsPublished)
		argIdx++
	}

	query += ` WHERE id = $1 RETURNING id, name, description, version, is_published, created_at, updated_at`

	var theme models.Theme
	err := s.db.QueryRow(ctx, query, args...).Scan(
		&theme.ID, &theme.Name, &theme.Description, &theme.Version, &theme.IsPublished, &theme.CreatedAt, &theme.UpdatedAt,
	)
	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update theme")
	}

	return &theme, nil
}

//encore:api auth method=DELETE path=/themes/:themeID
func (s *Service) DeleteTheme(ctx context.Context, themeID string) error {
	_, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	result, err := s.db.Exec(ctx, `DELETE FROM themes WHERE id = $1`, themeID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete theme")
	}

	if result.RowsAffected() == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "theme not found"}
	}

	return nil
}
