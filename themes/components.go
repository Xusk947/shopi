package themes

import (
	"context"
	"encoding/json"
	"time"

	"encore.app/themes/models"
	"encore.app/themes/utils"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

type CreateComponentParams struct {
	ComponentName string          `json:"component_name"`
	ComponentType string          `json:"component_type"`
	Config        json.RawMessage `json:"config"`
	Styles        json.RawMessage `json:"styles"`
	Variants      json.RawMessage `json:"variants"`
	DefaultProps  json.RawMessage `json:"default_props"`
	Template      json.RawMessage `json:"template"`
	Schema        json.RawMessage `json:"schema"` // UI schema for theme editor
	SortOrder     int             `json:"sort_order"`
}

//encore:api auth method=POST path=/themes/:themeID/components
func (s *Service) CreateComponent(ctx context.Context, themeID string, params *CreateComponentParams) (*models.ThemeComponent, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var themeExists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM themes WHERE id = $1)`, themeID).Scan(&themeExists)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to check theme existence")
	}
	if !themeExists {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme not found"}
	}

	componentID := uuid.New().String()
	now := time.Now()

	if params.Config == nil {
		params.Config = json.RawMessage("{}")
	}
	if params.Styles == nil {
		params.Styles = json.RawMessage("{}")
	}
	if params.Variants == nil {
		params.Variants = json.RawMessage("[]")
	}
	if params.DefaultProps == nil {
		params.DefaultProps = json.RawMessage("{}")
	}
	if params.Template == nil {
		params.Template = json.RawMessage("{}")
	}
	if params.Schema == nil {
		params.Schema = json.RawMessage(`{"settings":[]}`)
	}

	component := &models.ThemeComponent{
		ID:            componentID,
		ThemeID:       themeID,
		ComponentName: params.ComponentName,
		ComponentType: params.ComponentType,
		Config:        params.Config,
		Styles:        params.Styles,
		Variants:      params.Variants,
		DefaultProps:  params.DefaultProps,
		Template:      params.Template,
		Schema:        params.Schema,
		SortOrder:     params.SortOrder,
		IsActive:      true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_components (id, theme_id, component_name, component_type, config, styles, variants, default_props, template, schema, sort_order, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, component.ID, component.ThemeID, component.ComponentName, component.ComponentType, component.Config, component.Styles, component.Variants, component.DefaultProps, component.Template, component.Schema, component.SortOrder, component.IsActive, component.CreatedAt, component.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to create component")
	}

	return component, nil
}

//encore:api public method=GET path=/themes/:themeID/components/:componentID
func (s *Service) GetComponent(ctx context.Context, themeID string, componentID string) (*models.ThemeComponent, error) {
	var component models.ThemeComponent
	err := s.db.QueryRow(ctx, `
		SELECT id, theme_id, component_name, component_type, config, styles, variants, default_props, template, schema, sort_order, is_active, created_at, updated_at
		FROM theme_components
		WHERE id = $1 AND theme_id = $2
	`, componentID, themeID).Scan(
		&component.ID, &component.ThemeID, &component.ComponentName, &component.ComponentType,
		&component.Config, &component.Styles, &component.Variants, &component.DefaultProps,
		&component.Template, &component.Schema, &component.SortOrder, &component.IsActive, &component.CreatedAt, &component.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "component not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query component")
	}

	return &component, nil
}

type ListComponentsResponse struct {
	Components []models.ThemeComponent `json:"components"`
}

//encore:api public method=GET path=/themes/:themeID/components
func (s *Service) ListComponents(ctx context.Context, themeID string) (*ListComponentsResponse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, theme_id, component_name, component_type, config, styles, variants, default_props, template, schema, sort_order, is_active, created_at, updated_at
		FROM theme_components
		WHERE theme_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`, themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list components")
	}
	defer rows.Close()

	var components []models.ThemeComponent
	for rows.Next() {
		var component models.ThemeComponent
		if err := rows.Scan(
			&component.ID, &component.ThemeID, &component.ComponentName, &component.ComponentType,
			&component.Config, &component.Styles, &component.Variants, &component.DefaultProps,
			&component.Template, &component.Schema, &component.SortOrder, &component.IsActive, &component.CreatedAt, &component.UpdatedAt,
		); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan component")
		}
		components = append(components, component)
	}

	return &ListComponentsResponse{Components: components}, nil
}

type UpdateComponentParams struct {
	ComponentName *string          `json:"component_name,omitempty"`
	ComponentType *string          `json:"component_type,omitempty"`
	Config        *json.RawMessage `json:"config,omitempty"`
	Styles        *json.RawMessage `json:"styles,omitempty"`
	Variants      *json.RawMessage `json:"variants,omitempty"`
	DefaultProps  *json.RawMessage `json:"default_props,omitempty"`
	Template      *json.RawMessage `json:"template,omitempty"`
	Schema        *json.RawMessage `json:"schema,omitempty"` // UI schema for theme editor
	SortOrder     *int             `json:"sort_order,omitempty"`
	IsActive      *bool            `json:"is_active,omitempty"`
}

//encore:api auth method=PATCH path=/themes/:themeID/components/:componentID
func (s *Service) UpdateComponent(ctx context.Context, themeID string, componentID string, params *UpdateComponentParams) (*models.ThemeComponent, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM theme_components WHERE id = $1 AND theme_id = $2)`, componentID, themeID).Scan(&exists)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to check component existence")
	}
	if !exists {
		return nil, &errs.Error{Code: errs.NotFound, Message: "component not found"}
	}

	query := `UPDATE theme_components SET updated_at = NOW()`
	args := []interface{}{componentID, themeID}
	argIdx := 3

	if params.ComponentName != nil {
		query += `, component_name = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.ComponentName)
		argIdx++
	}
	if params.ComponentType != nil {
		query += `, component_type = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.ComponentType)
		argIdx++
	}
	if params.Config != nil && len(*params.Config) > 0 {
		query += `, config = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.Config)
		argIdx++
	}
	if params.Styles != nil && len(*params.Styles) > 0 {
		query += `, styles = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.Styles)
		argIdx++
	}
	if params.Variants != nil && len(*params.Variants) > 0 {
		query += `, variants = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.Variants)
		argIdx++
	}
	if params.DefaultProps != nil && len(*params.DefaultProps) > 0 {
		query += `, default_props = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.DefaultProps)
		argIdx++
	}
	if params.Template != nil && len(*params.Template) > 0 {
		query += `, template = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.Template)
		argIdx++
	}
	if params.Schema != nil && len(*params.Schema) > 0 {
		query += `, schema = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.Schema)
		argIdx++
	}
	if params.SortOrder != nil {
		query += `, sort_order = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.SortOrder)
		argIdx++
	}
	if params.IsActive != nil {
		query += `, is_active = ` + utils.BuildPlaceholder(argIdx)
		args = append(args, *params.IsActive)
		argIdx++
	}

	query += ` WHERE id = $1 AND theme_id = $2 RETURNING id, theme_id, component_name, component_type, config, styles, variants, default_props, template, schema, sort_order, is_active, created_at, updated_at`

	var component models.ThemeComponent
	err = s.db.QueryRow(ctx, query, args...).Scan(
		&component.ID, &component.ThemeID, &component.ComponentName, &component.ComponentType,
		&component.Config, &component.Styles, &component.Variants, &component.DefaultProps,
		&component.Template, &component.Schema, &component.SortOrder, &component.IsActive, &component.CreatedAt, &component.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update component")
	}

	return &component, nil
}

//encore:api auth method=DELETE path=/themes/:themeID/components/:componentID
func (s *Service) DeleteComponent(ctx context.Context, themeID string, componentID string) error {
	_, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	result, err := s.db.Exec(ctx, `
		DELETE FROM theme_components 
		WHERE id = $1 AND theme_id = $2
	`, componentID, themeID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete component")
	}

	if result.RowsAffected() == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "component not found"}
	}

	return nil
}
