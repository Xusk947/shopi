package themes

import (
	"context"
	"encoding/json"
	"time"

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
	Theme   *Theme        `json:"theme"`
	Globals *ThemeGlobals `json:"globals"`
}

//encore:api auth method=POST path=/themes
func (s *Service) CreateTheme(ctx context.Context, params *CreateThemeParams) (*CreateThemeResponse, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "user not authenticated",
		}
	}

	themeID := uuid.New().String()
	globalsID := uuid.New().String()

	defaultColors := ColorScheme{
		Primary:     "hsl(222.2 47.4% 11.2%)",
		Secondary:   "hsl(210 40% 96.1%)",
		Accent:      "hsl(210 40% 96.1%)",
		Background:  "hsl(0 0% 100%)",
		Foreground:  "hsl(222.2 84% 4.9%)",
		Muted:       "hsl(210 40% 96.1%)",
		MutedFg:     "hsl(215.4 16.3% 46.9%)",
		Card:        "hsl(0 0% 100%)",
		CardFg:      "hsl(222.2 84% 4.9%)",
		Popover:     "hsl(0 0% 100%)",
		PopoverFg:   "hsl(222.2 84% 4.9%)",
		Border:      "hsl(214.3 31.8% 91.4%)",
		Input:       "hsl(214.3 31.8% 91.4%)",
		Ring:        "hsl(222.2 84% 4.9%)",
		Destructive: "hsl(0 84.2% 60.2%)",
		Success:     "hsl(142.1 76.2% 36.3%)",
		Warning:     "hsl(38 92% 50%)",
		Info:        "hsl(199 89% 48%)",
		Custom:      make(map[string]string),
	}

	defaultTypography := Typography{
		FontFamily:     "Inter, system-ui, sans-serif",
		FontFamilyMono: "JetBrains Mono, monospace",
		FontSizeBase:   "16px",
		FontSizes: map[string]string{
			"xs":   "0.75rem",
			"sm":   "0.875rem",
			"base": "1rem",
			"lg":   "1.125rem",
			"xl":   "1.25rem",
			"2xl":  "1.5rem",
			"3xl":  "1.875rem",
			"4xl":  "2.25rem",
		},
		FontWeights: map[string]string{
			"light":     "300",
			"normal":    "400",
			"medium":    "500",
			"semibold":  "600",
			"bold":      "700",
			"extrabold": "800",
		},
		LineHeights: map[string]string{
			"tight":   "1.25",
			"normal":  "1.5",
			"relaxed": "1.75",
			"loose":   "2",
		},
	}

	defaultSpacing := Spacing{
		Base: "4px",
		Scale: map[string]string{
			"0":  "0",
			"1":  "0.25rem",
			"2":  "0.5rem",
			"3":  "0.75rem",
			"4":  "1rem",
			"5":  "1.25rem",
			"6":  "1.5rem",
			"8":  "2rem",
			"10": "2.5rem",
			"12": "3rem",
			"16": "4rem",
		},
	}

	defaultBorders := Borders{
		Radius: map[string]string{
			"none": "0",
			"sm":   "0.125rem",
			"md":   "0.375rem",
			"lg":   "0.5rem",
			"xl":   "0.75rem",
			"2xl":  "1rem",
			"full": "9999px",
		},
		Width: map[string]string{
			"0": "0",
			"1": "1px",
			"2": "2px",
			"4": "4px",
			"8": "8px",
		},
	}

	defaultShadows := Shadows{
		Small:  "0 1px 2px 0 rgb(0 0 0 / 0.05)",
		Medium: "0 4px 6px -1px rgb(0 0 0 / 0.1)",
		Large:  "0 10px 15px -3px rgb(0 0 0 / 0.1)",
		XLarge: "0 20px 25px -5px rgb(0 0 0 / 0.1)",
		Inner:  "inset 0 2px 4px 0 rgb(0 0 0 / 0.05)",
	}

	colorsJSON, _ := json.Marshal(defaultColors)
	typographyJSON, _ := json.Marshal(defaultTypography)
	spacingJSON, _ := json.Marshal(defaultSpacing)
	bordersJSON, _ := json.Marshal(defaultBorders)
	shadowsJSON, _ := json.Marshal(defaultShadows)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	theme := &Theme{
		ID:          themeID,
		Name:        params.Name,
		Description: params.Description,
		Version:     params.Version,
		IsPublished: false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO themes (id, name, description, version, is_published, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, theme.ID, theme.Name, theme.Description, theme.Version, theme.IsPublished, theme.CreatedAt, theme.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to create theme")
	}

	globals := &ThemeGlobals{
		ID:          globalsID,
		ThemeID:     themeID,
		Colors:      colorsJSON,
		Typography:  typographyJSON,
		Spacing:     spacingJSON,
		Borders:     bordersJSON,
		Shadows:     shadowsJSON,
		OtherStyles: json.RawMessage("{}"),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO theme_globals (id, theme_id, colors, typography, spacing, borders, shadows, other_styles, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, globals.ID, globals.ThemeID, globals.Colors, globals.Typography, globals.Spacing, globals.Borders, globals.Shadows, globals.OtherStyles, globals.CreatedAt, globals.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to create theme globals")
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	return &CreateThemeResponse{
		Theme:   theme,
		Globals: globals,
	}, nil
}

//encore:api public method=GET path=/themes/:themeID
func (s *Service) GetTheme(ctx context.Context, themeID string) (*Theme, error) {
	var theme Theme
	err := s.db.QueryRow(ctx, `
		SELECT id, name, description, version, is_published, created_at, updated_at
		FROM themes
		WHERE id = $1
	`, themeID).Scan(
		&theme.ID, &theme.Name, &theme.Description, &theme.Version, &theme.IsPublished, &theme.CreatedAt, &theme.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query theme")
	}

	return &theme, nil
}

type ListThemesResponse struct {
	Themes []Theme `json:"themes"`
}

//encore:api public method=GET path=/themes
func (s *Service) ListThemes(ctx context.Context) (*ListThemesResponse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, name, description, version, is_published, created_at, updated_at
		FROM themes
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query themes")
	}
	defer rows.Close()

	var themes []Theme
	for rows.Next() {
		var theme Theme
		err := rows.Scan(
			&theme.ID, &theme.Name, &theme.Description, &theme.Version, &theme.IsPublished, &theme.CreatedAt, &theme.UpdatedAt,
		)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan theme")
		}
		themes = append(themes, theme)
	}

	return &ListThemesResponse{Themes: themes}, nil
}

type UpdateThemeParams struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Version     *string `json:"version"`
	IsPublished *bool   `json:"is_published"`
}

//encore:api auth method=PATCH path=/themes/:themeID
func (s *Service) UpdateTheme(ctx context.Context, themeID string, params *UpdateThemeParams) (*Theme, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM themes WHERE id = $1)`, themeID).Scan(&exists)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to check theme existence")
	}
	if !exists {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme not found"}
	}

	query := `UPDATE themes SET updated_at = NOW()`
	args := []interface{}{themeID}
	argIdx := 2

	if params.Name != nil {
		query += `, name = ` + buildPlaceholder(argIdx)
		args = append(args, *params.Name)
		argIdx++
	}
	if params.Description != nil {
		query += `, description = ` + buildPlaceholder(argIdx)
		args = append(args, *params.Description)
		argIdx++
	}
	if params.Version != nil {
		query += `, version = ` + buildPlaceholder(argIdx)
		args = append(args, *params.Version)
		argIdx++
	}
	if params.IsPublished != nil {
		query += `, is_published = ` + buildPlaceholder(argIdx)
		args = append(args, *params.IsPublished)
		argIdx++
	}

	query += ` WHERE id = $1 RETURNING id, name, description, version, is_published, created_at, updated_at`

	var theme Theme
	err = s.db.QueryRow(ctx, query, args...).Scan(
		&theme.ID, &theme.Name, &theme.Description, &theme.Version, &theme.IsPublished, &theme.CreatedAt, &theme.UpdatedAt,
	)
	if err != nil {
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
