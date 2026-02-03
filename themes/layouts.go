package themes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"encore.app/themes/models"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"github.com/google/uuid"
)

// CreateLayoutParams defines parameters for creating a new layout.
type CreateLayoutParams struct {
	Name             string           `json:"name"`
	IsDefault        bool             `json:"is_default"`
	HeaderComponents *json.RawMessage `json:"header_components,omitempty"`
	FooterComponents *json.RawMessage `json:"footer_components,omitempty"`
}

// UpdateLayoutParams defines parameters for updating a layout.
type UpdateLayoutParams struct {
	Name             *string          `json:"name,omitempty"`
	IsDefault        *bool            `json:"is_default,omitempty"`
	HeaderComponents *json.RawMessage `json:"header_components,omitempty"`
	FooterComponents *json.RawMessage `json:"footer_components,omitempty"`
}

// ListLayoutsResponse contains a list of layouts.
type ListLayoutsResponse struct {
	Layouts []*models.ThemeLayout `json:"layouts"`
}

// CreateLayout creates a new layout for a theme.
//
//encore:api auth method=POST path=/themes/:themeID/layouts
func (s *Service) CreateLayout(ctx context.Context, themeID string, params *CreateLayoutParams) (*models.ThemeLayout, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	layoutID := uuid.New().String()
	now := time.Now()

	headerComponents := json.RawMessage("[]")
	if params.HeaderComponents != nil {
		headerComponents = *params.HeaderComponents
	}

	footerComponents := json.RawMessage("[]")
	if params.FooterComponents != nil {
		footerComponents = *params.FooterComponents
	}

	// If this is set as default, unset other defaults first
	if params.IsDefault {
		if _, err := s.db.Exec(ctx, `
			UPDATE theme_layouts SET is_default = false WHERE theme_id = $1
		`, themeID); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to unset default layouts")
		}
	}

	layout := &models.ThemeLayout{
		ID:               layoutID,
		ThemeID:          themeID,
		Name:             params.Name,
		IsDefault:        params.IsDefault,
		HeaderComponents: headerComponents,
		FooterComponents: footerComponents,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO theme_layouts (id, theme_id, name, is_default, header_components, footer_components, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, layout.ID, layout.ThemeID, layout.Name, layout.IsDefault, layout.HeaderComponents, layout.FooterComponents, layout.CreatedAt, layout.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to create layout")
	}

	return layout, nil
}

// GetLayout retrieves a specific layout by ID.
//
//encore:api public method=GET path=/themes/:themeID/layouts/:layoutID
func (s *Service) GetLayout(ctx context.Context, themeID string, layoutID string) (*models.ThemeLayout, error) {
	var layout models.ThemeLayout
	err := s.db.QueryRow(ctx, `
		SELECT id, theme_id, name, is_default, header_components, footer_components, created_at, updated_at
		FROM theme_layouts
		WHERE id = $1 AND theme_id = $2
	`, layoutID, themeID).Scan(
		&layout.ID, &layout.ThemeID, &layout.Name, &layout.IsDefault,
		&layout.HeaderComponents, &layout.FooterComponents,
		&layout.CreatedAt, &layout.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "layout not found")
	}
	return &layout, nil
}

// ListLayouts returns all layouts for a theme.
//
//encore:api public method=GET path=/themes/:themeID/layouts
func (s *Service) ListLayouts(ctx context.Context, themeID string) (*ListLayoutsResponse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, theme_id, name, is_default, header_components, footer_components, created_at, updated_at
		FROM theme_layouts
		WHERE theme_id = $1
		ORDER BY is_default DESC, name ASC
	`, themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list layouts")
	}
	defer rows.Close()

	layouts := []*models.ThemeLayout{}
	for rows.Next() {
		var layout models.ThemeLayout
		if err := rows.Scan(
			&layout.ID, &layout.ThemeID, &layout.Name, &layout.IsDefault,
			&layout.HeaderComponents, &layout.FooterComponents,
			&layout.CreatedAt, &layout.UpdatedAt,
		); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan layout")
		}
		layouts = append(layouts, &layout)
	}

	return &ListLayoutsResponse{Layouts: layouts}, nil
}

// UpdateLayout updates an existing layout.
//
//encore:api auth method=PATCH path=/themes/:themeID/layouts/:layoutID
func (s *Service) UpdateLayout(ctx context.Context, themeID string, layoutID string, params *UpdateLayoutParams) (*models.ThemeLayout, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	// If setting as default, unset others first
	if params.IsDefault != nil && *params.IsDefault {
		if _, err := s.db.Exec(ctx, `
			UPDATE theme_layouts SET is_default = false WHERE theme_id = $1 AND id != $2
		`, themeID, layoutID); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to unset default layouts")
		}
	}

	query := `UPDATE theme_layouts SET updated_at = NOW()`
	args := []interface{}{}
	argCount := 0

	if params.Name != nil {
		argCount++
		query += fmt.Sprintf(", name = $%d", argCount)
		args = append(args, *params.Name)
	}
	if params.IsDefault != nil {
		argCount++
		query += fmt.Sprintf(", is_default = $%d", argCount)
		args = append(args, *params.IsDefault)
	}
	if params.HeaderComponents != nil && len(*params.HeaderComponents) > 0 {
		argCount++
		query += fmt.Sprintf(", header_components = $%d", argCount)
		args = append(args, *params.HeaderComponents)
	}
	if params.FooterComponents != nil && len(*params.FooterComponents) > 0 {
		argCount++
		query += fmt.Sprintf(", footer_components = $%d", argCount)
		args = append(args, *params.FooterComponents)
	}

	query += fmt.Sprintf(" WHERE id = $%d AND theme_id = $%d", argCount+1, argCount+2)
	args = append(args, layoutID, themeID)

	query += ` RETURNING id, theme_id, name, is_default, header_components, footer_components, created_at, updated_at`

	var layout models.ThemeLayout
	err := s.db.QueryRow(ctx, query, args...).Scan(
		&layout.ID, &layout.ThemeID, &layout.Name, &layout.IsDefault,
		&layout.HeaderComponents, &layout.FooterComponents,
		&layout.CreatedAt, &layout.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update layout")
	}

	return &layout, nil
}

// DeleteLayout removes a layout from a theme.
//
//encore:api auth method=DELETE path=/themes/:themeID/layouts/:layoutID
func (s *Service) DeleteLayout(ctx context.Context, themeID string, layoutID string) error {
	_, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	result, err := s.db.Exec(ctx, `
		DELETE FROM theme_layouts WHERE id = $1 AND theme_id = $2
	`, layoutID, themeID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete layout")
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "layout not found"}
	}

	return nil
}

// GetDefaultLayout returns the default layout for a theme.
//
//encore:api public method=GET path=/themes/:themeID/default-layout
func (s *Service) GetDefaultLayout(ctx context.Context, themeID string) (*models.ThemeLayout, error) {
	var layout models.ThemeLayout
	err := s.db.QueryRow(ctx, `
		SELECT id, theme_id, name, is_default, header_components, footer_components, created_at, updated_at
		FROM theme_layouts
		WHERE theme_id = $1 AND is_default = true
		LIMIT 1
	`, themeID).Scan(
		&layout.ID, &layout.ThemeID, &layout.Name, &layout.IsDefault,
		&layout.HeaderComponents, &layout.FooterComponents,
		&layout.CreatedAt, &layout.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "default layout not found")
	}
	return &layout, nil
}
