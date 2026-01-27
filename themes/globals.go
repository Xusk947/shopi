package themes

import (
	"context"
	"encoding/json"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
)

//encore:api public method=GET path=/themes/:themeID/globals
func (s *Service) GetThemeGlobals(ctx context.Context, themeID string) (*ThemeGlobals, error) {
	var globals ThemeGlobals
	err := s.db.QueryRow(ctx, `
		SELECT id, theme_id, colors, typography, spacing, borders, shadows, other_styles, created_at, updated_at
		FROM theme_globals
		WHERE theme_id = $1
	`, themeID).Scan(
		&globals.ID, &globals.ThemeID, &globals.Colors, &globals.Typography, &globals.Spacing,
		&globals.Borders, &globals.Shadows, &globals.OtherStyles, &globals.CreatedAt, &globals.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme globals not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query theme globals")
	}

	return &globals, nil
}

type UpdateThemeGlobalsParams struct {
	Colors      json.RawMessage `json:"colors,omitempty"`
	Typography  json.RawMessage `json:"typography,omitempty"`
	Spacing     json.RawMessage `json:"spacing,omitempty"`
	Borders     json.RawMessage `json:"borders,omitempty"`
	Shadows     json.RawMessage `json:"shadows,omitempty"`
	OtherStyles json.RawMessage `json:"other_styles,omitempty"`
}

//encore:api auth method=PATCH path=/themes/:themeID/globals
func (s *Service) UpdateThemeGlobals(ctx context.Context, themeID string, params *UpdateThemeGlobalsParams) (*ThemeGlobals, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM theme_globals WHERE theme_id = $1)`, themeID).Scan(&exists)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to check theme globals existence")
	}
	if !exists {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme globals not found"}
	}

	query := `UPDATE theme_globals SET updated_at = NOW()`
	args := []interface{}{themeID}
	argIdx := 2

	if params.Colors != nil && len(params.Colors) > 0 {
		query += `, colors = ` + buildPlaceholder(argIdx)
		args = append(args, params.Colors)
		argIdx++
	}
	if params.Typography != nil && len(params.Typography) > 0 {
		query += `, typography = ` + buildPlaceholder(argIdx)
		args = append(args, params.Typography)
		argIdx++
	}
	if params.Spacing != nil && len(params.Spacing) > 0 {
		query += `, spacing = ` + buildPlaceholder(argIdx)
		args = append(args, params.Spacing)
		argIdx++
	}
	if params.Borders != nil && len(params.Borders) > 0 {
		query += `, borders = ` + buildPlaceholder(argIdx)
		args = append(args, params.Borders)
		argIdx++
	}
	if params.Shadows != nil && len(params.Shadows) > 0 {
		query += `, shadows = ` + buildPlaceholder(argIdx)
		args = append(args, params.Shadows)
		argIdx++
	}
	if params.OtherStyles != nil && len(params.OtherStyles) > 0 {
		query += `, other_styles = ` + buildPlaceholder(argIdx)
		args = append(args, params.OtherStyles)
		argIdx++
	}

	query += ` WHERE theme_id = $1 RETURNING id, theme_id, colors, typography, spacing, borders, shadows, other_styles, created_at, updated_at`

	var globals ThemeGlobals
	err = s.db.QueryRow(ctx, query, args...).Scan(
		&globals.ID, &globals.ThemeID, &globals.Colors, &globals.Typography, &globals.Spacing,
		&globals.Borders, &globals.Shadows, &globals.OtherStyles, &globals.CreatedAt, &globals.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update theme globals")
	}

	return &globals, nil
}

type UpdateColorsParams struct {
	Colors json.RawMessage `json:"colors"`
}

//encore:api auth method=PATCH path=/themes/:themeID/globals/colors
func (s *Service) UpdateColors(ctx context.Context, themeID string, params *UpdateColorsParams) (*ThemeGlobals, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var globals ThemeGlobals
	err := s.db.QueryRow(ctx, `
		UPDATE theme_globals 
		SET colors = $2, updated_at = NOW()
		WHERE theme_id = $1
		RETURNING id, theme_id, colors, typography, spacing, borders, shadows, other_styles, created_at, updated_at
	`, themeID, params.Colors).Scan(
		&globals.ID, &globals.ThemeID, &globals.Colors, &globals.Typography, &globals.Spacing,
		&globals.Borders, &globals.Shadows, &globals.OtherStyles, &globals.CreatedAt, &globals.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme globals not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update colors")
	}

	return &globals, nil
}

type UpdateTypographyParams struct {
	Typography json.RawMessage `json:"typography"`
}

//encore:api auth method=PATCH path=/themes/:themeID/globals/typography
func (s *Service) UpdateTypography(ctx context.Context, themeID string, params *UpdateTypographyParams) (*ThemeGlobals, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var globals ThemeGlobals
	err := s.db.QueryRow(ctx, `
		UPDATE theme_globals 
		SET typography = $2, updated_at = NOW()
		WHERE theme_id = $1
		RETURNING id, theme_id, colors, typography, spacing, borders, shadows, other_styles, created_at, updated_at
	`, themeID, params.Typography).Scan(
		&globals.ID, &globals.ThemeID, &globals.Colors, &globals.Typography, &globals.Spacing,
		&globals.Borders, &globals.Shadows, &globals.OtherStyles, &globals.CreatedAt, &globals.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme globals not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update typography")
	}

	return &globals, nil
}

type UpdateSpacingParams struct {
	Spacing json.RawMessage `json:"spacing"`
}

//encore:api auth method=PATCH path=/themes/:themeID/globals/spacing
func (s *Service) UpdateSpacing(ctx context.Context, themeID string, params *UpdateSpacingParams) (*ThemeGlobals, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var globals ThemeGlobals
	err := s.db.QueryRow(ctx, `
		UPDATE theme_globals 
		SET spacing = $2, updated_at = NOW()
		WHERE theme_id = $1
		RETURNING id, theme_id, colors, typography, spacing, borders, shadows, other_styles, created_at, updated_at
	`, themeID, params.Spacing).Scan(
		&globals.ID, &globals.ThemeID, &globals.Colors, &globals.Typography, &globals.Spacing,
		&globals.Borders, &globals.Shadows, &globals.OtherStyles, &globals.CreatedAt, &globals.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme globals not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update spacing")
	}

	return &globals, nil
}
