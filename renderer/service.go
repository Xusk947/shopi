package renderer

import (
	"context"
	"encoding/json"

	"encore.app/themes"
	"encore.app/themes/models"
	"encore.dev/beta/errs"
)

//encore:service
type Service struct{}

func initService() (*Service, error) {
	return &Service{}, nil
}

// PageRenderData contains all data needed to render a page
type PageRenderData struct {
	Page       models.ThemePage      `json:"page"`
	Components []ComponentRenderData `json:"components"`
	Globals    models.ThemeGlobals   `json:"globals"`
	Theme      models.Theme          `json:"theme"`
}

type ComponentRenderData struct {
	PageComponent models.PageComponent  `json:"page_component"`
	Component     models.ThemeComponent `json:"component"`
}

// GetPageRenderDataParams defines parameters for fetching page render data
type GetPageRenderDataParams struct {
	Route string `query:"route"`
}

//encore:api public method=GET path=/renderer/shop/:shopID/page
func (s *Service) GetPageRenderData(ctx context.Context, shopID string, params *GetPageRenderDataParams) (*PageRenderData, error) {
	route := params.Route
	// Get shop's active theme
	shopTheme, err := themes.GetOrCreateShopTheme(ctx, shopID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "shop theme not found")
	}

	// Get all pages for the theme
	pagesResp, err := themes.ListPages(ctx, shopTheme.Theme.ID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list pages")
	}

	// Find the page with matching route
	var targetPage *models.ThemePage
	for _, page := range pagesResp.Pages {
		if page.Route == route {
			targetPage = page
			break
		}
	}

	if targetPage == nil {
		return nil, &errs.Error{Code: errs.NotFound, Message: "page not found for route: " + route}
	}

	// Get page with components
	pageWithComponents, err := themes.GetPageWithComponents(ctx, targetPage.ID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to get page components")
	}

	// Convert to render data
	var components []ComponentRenderData
	for _, comp := range pageWithComponents.Components {
		components = append(components, ComponentRenderData{
			PageComponent: comp.PageComponent,
			Component:     comp.Component,
		})
	}

	return &PageRenderData{
		Page:       pageWithComponents.Page,
		Components: components,
		Globals:    *shopTheme.Globals,
		Theme:      *shopTheme.Theme,
	}, nil
}

// ListShopPagesResponse contains all pages for a shop
type ListShopPagesResponse struct {
	Pages   []*models.ThemePage `json:"pages"`
	Theme   models.Theme        `json:"theme"`
	Globals models.ThemeGlobals `json:"globals"`
}

//encore:api public method=GET path=/renderer/shop/:shopID/pages
func (s *Service) ListShopPages(ctx context.Context, shopID string) (*ListShopPagesResponse, error) {
	// Get shop's active theme
	shopTheme, err := themes.GetOrCreateShopTheme(ctx, shopID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "shop theme not found")
	}

	// Get all pages for the theme
	pagesResp, err := themes.ListPages(ctx, shopTheme.Theme.ID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list pages")
	}

	return &ListShopPagesResponse{
		Pages:   pagesResp.Pages,
		Theme:   *shopTheme.Theme,
		Globals: *shopTheme.Globals,
	}, nil
}

// ComponentLibraryResponse contains all available components
type ComponentLibraryResponse struct {
	Components []models.ThemeComponent `json:"components"`
}

//encore:api public method=GET path=/renderer/shop/:shopID/components
func (s *Service) GetComponentLibrary(ctx context.Context, shopID string) (*ComponentLibraryResponse, error) {
	// Get shop's active theme
	shopTheme, err := themes.GetOrCreateShopTheme(ctx, shopID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "shop theme not found")
	}

	// Get all components for the theme
	componentsResp, err := themes.ListComponents(ctx, shopTheme.Theme.ID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list components")
	}

	return &ComponentLibraryResponse{
		Components: componentsResp.Components,
	}, nil
}

// RenderConfig contains configuration for rendering
type RenderConfig struct {
	BaseURL     string          `json:"base_url"`
	CDNUrl      string          `json:"cdn_url"`
	Environment string          `json:"environment"`
	Features    json.RawMessage `json:"features"`
}

//encore:api public method=GET path=/renderer/config
func (s *Service) GetRenderConfig(ctx context.Context) (*RenderConfig, error) {
	featuresJSON, _ := json.Marshal(map[string]bool{
		"dynamicRouting": true,
		"productSearch":  true,
		"cart":           true,
	})
	return &RenderConfig{
		BaseURL:     "/preview",
		CDNUrl:      "/media",
		Environment: "preview",
		Features:    featuresJSON,
	}, nil
}
