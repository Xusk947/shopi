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

// CreatePageParams defines the parameters for creating a new page
type CreatePageParams struct {
	ThemeID      string           `json:"theme_id"`
	Route        string           `json:"route"`
	Title        string           `json:"title"`
	Description  *string          `json:"description,omitempty"`
	MetaData     *json.RawMessage `json:"meta_data,omitempty"`
	IsDynamic    bool             `json:"is_dynamic"`
	LayoutConfig *json.RawMessage `json:"layout_config,omitempty"`
	SEOConfig    *json.RawMessage `json:"seo_config,omitempty"`
	SortOrder    int              `json:"sort_order"`
}

// UpdatePageParams defines the parameters for updating a page
type UpdatePageParams struct {
	Route        *string          `json:"route,omitempty"`
	Title        *string          `json:"title,omitempty"`
	Description  *string          `json:"description,omitempty"`
	MetaData     *json.RawMessage `json:"meta_data,omitempty"`
	IsDynamic    *bool            `json:"is_dynamic,omitempty"`
	LayoutConfig *json.RawMessage `json:"layout_config,omitempty"`
	SEOConfig    *json.RawMessage `json:"seo_config,omitempty"`
	IsActive     *bool            `json:"is_active,omitempty"`
	SortOrder    *int             `json:"sort_order,omitempty"`
}

// AddComponentToPageParams defines the parameters for adding a component to a page
type AddComponentToPageParams struct {
	PageID      string           `json:"page_id"`
	ComponentID string           `json:"component_id"`
	Section     string           `json:"section"`
	SortOrder   int              `json:"sort_order"`
	Props       *json.RawMessage `json:"props,omitempty"`
	Conditions  *json.RawMessage `json:"conditions,omitempty"`
}

// UpdatePageComponentParams defines the parameters for updating a page component
type UpdatePageComponentParams struct {
	SortOrder  *int             `json:"sort_order,omitempty"`
	Props      *json.RawMessage `json:"props,omitempty"`
	Conditions *json.RawMessage `json:"conditions,omitempty"`
	IsActive   *bool            `json:"is_active,omitempty"`
}

// GetPageWithComponentsResponse includes page details with all its components
type GetPageWithComponentsResponse struct {
	Page       models.ThemePage `json:"page"`
	Components []ComponentInfo  `json:"components"`
}

type ComponentInfo struct {
	PageComponent models.PageComponent  `json:"page_component"`
	Component     models.ThemeComponent `json:"component"`
}

//encore:api auth method=POST path=/themes/:themeID/pages
func (s *Service) CreatePage(ctx context.Context, themeID string, params *CreatePageParams) (*models.ThemePage, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	pageID := uuid.New().String()
	now := time.Now()

	// Handle optional fields with defaults
	metaData := json.RawMessage("{}")
	if params.MetaData != nil {
		metaData = *params.MetaData
	}

	layoutConfig := json.RawMessage("{}")
	if params.LayoutConfig != nil {
		layoutConfig = *params.LayoutConfig
	}

	seoConfig := json.RawMessage("{}")
	if params.SEOConfig != nil {
		seoConfig = *params.SEOConfig
	}

	page := &models.ThemePage{
		ID:           pageID,
		ThemeID:      themeID,
		Route:        params.Route,
		Title:        params.Title,
		Description:  params.Description,
		MetaData:     metaData,
		IsDynamic:    false, // Default to static
		LayoutConfig: layoutConfig,
		SEOConfig:    seoConfig,
		IsActive:     true,
		SortOrder:    params.SortOrder,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO theme_pages (id, theme_id, route, title, description, meta_data, is_dynamic, layout_config, seo_config, is_active, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, page.ID, page.ThemeID, page.Route, page.Title, page.Description, page.MetaData, page.IsDynamic, page.LayoutConfig, page.SEOConfig, page.IsActive, page.SortOrder, page.CreatedAt, page.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to create page")
	}

	return page, nil
}

//encore:api public method=GET path=/themes/:themeID/pages/:pageID
func (s *Service) GetPage(ctx context.Context, themeID string, pageID string) (*models.ThemePage, error) {
	var page models.ThemePage
	err := s.db.QueryRow(ctx, `
		SELECT id, theme_id, route, title, description, meta_data, is_dynamic, layout_config, seo_config, is_active, sort_order, created_at, updated_at
		FROM theme_pages
		WHERE id = $1 AND theme_id = $2
	`, pageID, themeID).Scan(
		&page.ID, &page.ThemeID, &page.Route, &page.Title, &page.Description, &page.MetaData, &page.IsDynamic, &page.LayoutConfig, &page.SEOConfig, &page.IsActive, &page.SortOrder, &page.CreatedAt, &page.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "page not found")
	}
	return &page, nil
}

type ListPagesResponse struct {
	Pages []*models.ThemePage `json:"pages"`
}

//encore:api public method=GET path=/themes/:themeID/pages
func (s *Service) ListPages(ctx context.Context, themeID string) (*ListPagesResponse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, theme_id, route, title, description, meta_data, is_dynamic, layout_config, seo_config, is_active, sort_order, created_at, updated_at
		FROM theme_pages
		WHERE theme_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`, themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list pages")
	}
	defer rows.Close()

	pages := []*models.ThemePage{}
	for rows.Next() {
		var page models.ThemePage
		if err := rows.Scan(
			&page.ID, &page.ThemeID, &page.Route, &page.Title, &page.Description, &page.MetaData, &page.IsDynamic, &page.LayoutConfig, &page.SEOConfig, &page.IsActive, &page.SortOrder, &page.CreatedAt, &page.UpdatedAt,
		); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan page")
		}
		pages = append(pages, &page)
	}

	return &ListPagesResponse{Pages: pages}, nil
}

//encore:api auth method=PATCH path=/themes/:themeID/pages/:pageID
func (s *Service) UpdatePage(ctx context.Context, themeID string, pageID string, params *UpdatePageParams) (*models.ThemePage, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	query := `UPDATE theme_pages SET updated_at = NOW()`
	args := []interface{}{}
	argCount := 0

	if params.Route != nil {
		argCount++
		query += fmt.Sprintf(", route = $%d", argCount)
		args = append(args, *params.Route)
	}
	if params.Title != nil {
		argCount++
		query += fmt.Sprintf(", title = $%d", argCount)
		args = append(args, *params.Title)
	}
	if params.Description != nil {
		argCount++
		query += fmt.Sprintf(", description = $%d", argCount)
		args = append(args, *params.Description)
	}
	if params.MetaData != nil && len(*params.MetaData) > 0 {
		argCount++
		query += fmt.Sprintf(", meta_data = $%d", argCount)
		args = append(args, *params.MetaData)
	}
	if params.IsDynamic != nil {
		argCount++
		query += fmt.Sprintf(", is_dynamic = $%d", argCount)
		args = append(args, *params.IsDynamic)
	}
	if params.LayoutConfig != nil && len(*params.LayoutConfig) > 0 {
		argCount++
		query += fmt.Sprintf(", layout_config = $%d", argCount)
		args = append(args, *params.LayoutConfig)
	}
	if params.SEOConfig != nil && len(*params.SEOConfig) > 0 {
		argCount++
		query += fmt.Sprintf(", seo_config = $%d", argCount)
		args = append(args, *params.SEOConfig)
	}
	if params.IsActive != nil {
		argCount++
		query += fmt.Sprintf(", is_active = $%d", argCount)
		args = append(args, *params.IsActive)
	}
	if params.SortOrder != nil {
		argCount++
		query += fmt.Sprintf(", sort_order = $%d", argCount)
		args = append(args, *params.SortOrder)
	}

	query += fmt.Sprintf(" WHERE id = $%d AND theme_id = $%d", argCount+1, argCount+2)
	args = append(args, pageID, themeID)

	query += ` RETURNING id, theme_id, route, title, description, meta_data, is_dynamic, layout_config, seo_config, is_active, sort_order, created_at, updated_at`

	var page models.ThemePage
	err := s.db.QueryRow(ctx, query, args...).Scan(
		&page.ID, &page.ThemeID, &page.Route, &page.Title, &page.Description,
		&page.MetaData, &page.IsDynamic, &page.LayoutConfig, &page.SEOConfig,
		&page.IsActive, &page.SortOrder, &page.CreatedAt, &page.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update page")
	}

	return &page, nil
}

//encore:api auth method=DELETE path=/themes/:themeID/pages/:pageID
func (s *Service) DeletePage(ctx context.Context, themeID string, pageID string) error {
	_, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	_, err := s.db.Exec(ctx, `
		DELETE FROM theme_pages WHERE id = $1 AND theme_id = $2
	`, pageID, themeID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete page")
	}

	return nil
}

//encore:api auth method=POST path=/pages/:pageID/components
func (s *Service) AddComponentToPage(ctx context.Context, pageID string, params *AddComponentToPageParams) (*models.PageComponent, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	componentID := uuid.New().String()
	now := time.Now()

	props := json.RawMessage("{}")
	if params.Props != nil {
		props = *params.Props
	}

	conditions := json.RawMessage("{}")
	if params.Conditions != nil {
		conditions = *params.Conditions
	}

	comp := &models.PageComponent{
		ID:          componentID,
		PageID:      pageID,
		ComponentID: params.ComponentID, // Reference to ThemeComponent
		Section:     params.Section,
		SortOrder:   params.SortOrder,
		Props:       props,
		Conditions:  conditions,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO page_components (id, page_id, component_id, section, sort_order, props, conditions, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, comp.ID, comp.PageID, comp.ComponentID, comp.Section, comp.SortOrder, comp.Props, comp.Conditions, comp.IsActive, comp.CreatedAt, comp.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to add component to page")
	}

	return comp, nil
}

//encore:api auth method=GET path=/pages/:pageID/with-components
func (s *Service) GetPageWithComponents(ctx context.Context, pageID string) (*GetPageWithComponentsResponse, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var page models.ThemePage
	err := s.db.QueryRow(ctx, `
		SELECT id, theme_id, route, title, description, meta_data, is_dynamic, layout_config, seo_config, is_active, sort_order, created_at, updated_at
		FROM theme_pages
		WHERE id = $1
	`, pageID).Scan(
		&page.ID, &page.ThemeID, &page.Route, &page.Title, &page.Description,
		&page.MetaData, &page.IsDynamic, &page.LayoutConfig, &page.SEOConfig,
		&page.IsActive, &page.SortOrder, &page.CreatedAt, &page.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "page not found")
	}

	rows, err := s.db.Query(ctx, `
		SELECT 
			pc.id, pc.page_id, pc.component_id, pc.section, pc.sort_order, pc.props, pc.conditions, pc.is_active, pc.created_at, pc.updated_at,
			tc.id, tc.theme_id, tc.component_name, tc.component_type, tc.config, tc.styles, tc.variants, tc.default_props, tc.template, tc.sort_order, tc.is_active, tc.created_at, tc.updated_at
		FROM page_components pc
		JOIN theme_components tc ON pc.component_id = tc.id
		WHERE pc.page_id = $1 AND pc.is_active = true
		ORDER BY pc.section, pc.sort_order
	`, pageID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to get page components")
	}
	defer rows.Close()

	var components []ComponentInfo
	for rows.Next() {
		var ci ComponentInfo
		if err := rows.Scan(
			&ci.PageComponent.ID, &ci.PageComponent.PageID, &ci.PageComponent.ComponentID,
			&ci.PageComponent.Section, &ci.PageComponent.SortOrder, &ci.PageComponent.Props,
			&ci.PageComponent.Conditions, &ci.PageComponent.IsActive,
			&ci.PageComponent.CreatedAt, &ci.PageComponent.UpdatedAt,
			&ci.Component.ID, &ci.Component.ThemeID, &ci.Component.ComponentName,
			&ci.Component.ComponentType, &ci.Component.Config, &ci.Component.Styles,
			&ci.Component.Variants, &ci.Component.DefaultProps, &ci.Component.Template,
			&ci.Component.SortOrder, &ci.Component.IsActive,
			&ci.Component.CreatedAt, &ci.Component.UpdatedAt,
		); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan component")
		}
		components = append(components, ci)
	}

	return &GetPageWithComponentsResponse{
		Page:       page,
		Components: components,
	}, nil
}

//encore:api auth method=PATCH path=/page-components/:pageComponentID
func (s *Service) UpdatePageComponent(ctx context.Context, pageComponentID string, params *UpdatePageComponentParams) (*models.PageComponent, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	query := `UPDATE page_components SET updated_at = NOW()`
	args := []interface{}{}
	argCount := 1

	if params.SortOrder != nil {
		argCount++
		query += `, sort_order = $` + string(rune(argCount+'0'-1))
		args = append(args, *params.SortOrder)
	}
	if params.Props != nil && len(*params.Props) > 0 {
		argCount++
		query += `, props = $` + string(rune(argCount+'0'-1))
		args = append(args, *params.Props)
	}
	if params.Conditions != nil && len(*params.Conditions) > 0 {
		argCount++
		query += `, conditions = $` + string(rune(argCount+'0'-1))
		args = append(args, *params.Conditions)
	}
	if params.IsActive != nil {
		argCount++
		query += `, is_active = $` + string(rune(argCount+'0'-1))
		args = append(args, *params.IsActive)
	}

	query += ` WHERE id = $` + string(rune(argCount+'0'))
	args = append(args, pageComponentID)

	query += ` RETURNING id, page_id, component_id, section, sort_order, props, conditions, is_active, created_at, updated_at`

	var pc models.PageComponent
	err := themesDB.QueryRow(ctx, query, args...).Scan(
		&pc.ID, &pc.PageID, &pc.ComponentID, &pc.Section, &pc.SortOrder,
		&pc.Props, &pc.Conditions, &pc.IsActive, &pc.CreatedAt, &pc.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update page component")
	}

	return &pc, nil
}

//encore:api auth method=DELETE path=/page-components/:pageComponentID
func (s *Service) RemoveComponentFromPage(ctx context.Context, pageComponentID string) error {
	_, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	_, err := themesDB.Exec(ctx, `
		DELETE FROM page_components WHERE id = $1
	`, pageComponentID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to remove component from page")
	}

	return nil
}
