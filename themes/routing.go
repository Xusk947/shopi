package themes

import (
	"context"
	"regexp"
	"strings"

	"encore.app/themes/models"
	"encore.dev/beta/errs"
)

// RouteResolveParams defines the query parameter for route resolution.
type RouteResolveParams struct {
	Route string `query:"route"` // The URL path to resolve, e.g. "/products/nike-air-max"
}

// ResolvedPageResponse contains the resolved page with layout and components.
type ResolvedPageResponse struct {
	Page       *models.ThemePage   `json:"page"`
	Layout     *models.ThemeLayout `json:"layout,omitempty"`
	Components []ComponentInfo     `json:"components"`
	RouteMatch *RouteMatchInfo     `json:"route_match,omitempty"`
}

// RouteMatchInfo contains information about dynamic route matching.
type RouteMatchInfo struct {
	IsStatic   bool              `json:"is_static"`
	Pattern    string            `json:"pattern,omitempty"`
	DataSource string            `json:"data_source,omitempty"`
	Params     map[string]string `json:"params,omitempty"` // Extracted route params like {slug: "nike-air-max"}
}

// ResolvePageByRoute resolves a page by its URL path for a given shop.
// Supports both static routes ("/about") and dynamic routes ("/products/:slug").
//
//encore:api public method=GET path=/shop-themes/resolve/:shopID
func (s *Service) ResolvePageByRoute(ctx context.Context, shopID string, params *RouteResolveParams) (*ResolvedPageResponse, error) {
	route := params.Route
	if route == "" {
		route = "/"
	}

	// First, get the active theme for this shop
	var themeID string
	err := s.db.QueryRow(ctx, `
		SELECT theme_id FROM shop_themes
		WHERE shop_id = $1 AND is_active = true
		LIMIT 1
	`, shopID).Scan(&themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "no active theme found for shop")
	}

	// Try to find an exact match first (static route)
	var page models.ThemePage
	err = s.db.QueryRow(ctx, `
		SELECT id, theme_id, route, title, description, meta_data, is_dynamic, 
		       route_pattern, data_source, layout_id, layout_config, seo_config, 
		       is_active, sort_order, created_at, updated_at
		FROM theme_pages
		WHERE theme_id = $1 AND route = $2 AND is_active = true
		LIMIT 1
	`, themeID, route).Scan(
		&page.ID, &page.ThemeID, &page.Route, &page.Title, &page.Description,
		&page.MetaData, &page.IsDynamic, &page.RoutePattern, &page.DataSource,
		&page.LayoutID, &page.LayoutConfig, &page.SEOConfig, &page.IsActive,
		&page.SortOrder, &page.CreatedAt, &page.UpdatedAt,
	)

	var routeMatch *RouteMatchInfo

	if err != nil {
		// No exact match, try dynamic route matching
		page, routeMatch, err = s.matchDynamicRoute(ctx, themeID, route)
		if err != nil {
			return nil, errs.WrapCode(err, errs.NotFound, "page not found for route")
		}
	} else {
		routeMatch = &RouteMatchInfo{
			IsStatic: true,
		}
	}

	// Get layout if exists
	var layout *models.ThemeLayout
	if page.LayoutID != nil && *page.LayoutID != "" {
		var l models.ThemeLayout
		err = s.db.QueryRow(ctx, `
			SELECT id, theme_id, name, is_default, header_components, footer_components, created_at, updated_at
			FROM theme_layouts
			WHERE id = $1
		`, *page.LayoutID).Scan(
			&l.ID, &l.ThemeID, &l.Name, &l.IsDefault,
			&l.HeaderComponents, &l.FooterComponents,
			&l.CreatedAt, &l.UpdatedAt,
		)
		if err == nil {
			layout = &l
		}
	} else {
		// Try to get default layout for theme
		var l models.ThemeLayout
		err = s.db.QueryRow(ctx, `
			SELECT id, theme_id, name, is_default, header_components, footer_components, created_at, updated_at
			FROM theme_layouts
			WHERE theme_id = $1 AND is_default = true
			LIMIT 1
		`, themeID).Scan(
			&l.ID, &l.ThemeID, &l.Name, &l.IsDefault,
			&l.HeaderComponents, &l.FooterComponents,
			&l.CreatedAt, &l.UpdatedAt,
		)
		if err == nil {
			layout = &l
		}
	}

	// Get page components
	rows, err := s.db.Query(ctx, `
		SELECT 
			pc.id, pc.page_id, pc.component_id, pc.section, pc.sort_order, pc.props, pc.conditions, pc.is_active, pc.created_at, pc.updated_at,
			tc.id, tc.theme_id, tc.component_name, tc.component_type, tc.config, tc.styles, tc.variants, tc.default_props, tc.template, tc.schema, tc.sort_order, tc.is_active, tc.created_at, tc.updated_at
		FROM page_components pc
		JOIN theme_components tc ON pc.component_id = tc.id
		WHERE pc.page_id = $1 AND pc.is_active = true
		ORDER BY pc.section, pc.sort_order
	`, page.ID)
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
			&ci.Component.Schema, &ci.Component.SortOrder, &ci.Component.IsActive,
			&ci.Component.CreatedAt, &ci.Component.UpdatedAt,
		); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan component")
		}
		components = append(components, ci)
	}

	return &ResolvedPageResponse{
		Page:       &page,
		Layout:     layout,
		Components: components,
		RouteMatch: routeMatch,
	}, nil
}

// matchDynamicRoute finds a page that matches the given route using pattern matching.
func (s *Service) matchDynamicRoute(ctx context.Context, themeID, route string) (models.ThemePage, *RouteMatchInfo, error) {
	// Get all dynamic pages for this theme
	rows, err := s.db.Query(ctx, `
		SELECT id, theme_id, route, title, description, meta_data, is_dynamic, 
		       route_pattern, data_source, layout_id, layout_config, seo_config, 
		       is_active, sort_order, created_at, updated_at
		FROM theme_pages
		WHERE theme_id = $1 AND is_dynamic = true AND route_pattern IS NOT NULL AND is_active = true
	`, themeID)
	if err != nil {
		return models.ThemePage{}, nil, err
	}
	defer rows.Close()

	routeParts := strings.Split(strings.Trim(route, "/"), "/")

	for rows.Next() {
		var page models.ThemePage
		if err := rows.Scan(
			&page.ID, &page.ThemeID, &page.Route, &page.Title, &page.Description,
			&page.MetaData, &page.IsDynamic, &page.RoutePattern, &page.DataSource,
			&page.LayoutID, &page.LayoutConfig, &page.SEOConfig, &page.IsActive,
			&page.SortOrder, &page.CreatedAt, &page.UpdatedAt,
		); err != nil {
			continue
		}

		if page.RoutePattern == nil {
			continue
		}

		params, matched := matchRoutePattern(*page.RoutePattern, routeParts)
		if matched {
			dataSource := ""
			if page.DataSource != nil {
				dataSource = *page.DataSource
			}

			return page, &RouteMatchInfo{
				IsStatic:   false,
				Pattern:    *page.RoutePattern,
				DataSource: dataSource,
				Params:     params,
			}, nil
		}
	}

	return models.ThemePage{}, nil, errs.B().Code(errs.NotFound).Msg("no matching dynamic route").Err()
}

// matchRoutePattern checks if a route matches a pattern and extracts parameters.
// Pattern: "/products/:slug" matches "/products/nike-air-max" -> {slug: "nike-air-max"}
func matchRoutePattern(pattern string, routeParts []string) (map[string]string, bool) {
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")

	if len(patternParts) != len(routeParts) {
		return nil, false
	}

	params := make(map[string]string)

	for i, part := range patternParts {
		if strings.HasPrefix(part, ":") {
			// Dynamic segment - extract parameter
			paramName := strings.TrimPrefix(part, ":")
			params[paramName] = routeParts[i]
		} else if strings.HasPrefix(part, "*") {
			// Wildcard - match everything remaining
			paramName := strings.TrimPrefix(part, "*")
			params[paramName] = strings.Join(routeParts[i:], "/")
			return params, true
		} else if !matchSegment(part, routeParts[i]) {
			// Static segment must match exactly
			return nil, false
		}
	}

	return params, true
}

// matchSegment checks if a static segment matches (case-insensitive).
func matchSegment(pattern, segment string) bool {
	// Simple case-insensitive match
	return strings.EqualFold(pattern, segment)
}

// patternToRegex converts a route pattern to a regex for more complex matching.
// Currently unused but available for future enhancements.
func patternToRegex(pattern string) *regexp.Regexp {
	// Replace :param with named capture group
	regexPattern := regexp.MustCompile(`:(\w+)`).ReplaceAllString(pattern, `(?P<$1>[^/]+)`)
	// Replace *param with greedy capture
	regexPattern = regexp.MustCompile(`\*(\w+)`).ReplaceAllString(regexPattern, `(?P<$1>.+)`)
	// Escape slashes and anchor
	regexPattern = "^" + regexPattern + "$"

	return regexp.MustCompile(regexPattern)
}
