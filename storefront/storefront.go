package storefront

import (
	"context"
	"strings"
)

//encore:service
type Service struct{}

// ResolveScreenResponse tells the SDUI client which screen to render and which data to fetch.
type ResolveScreenResponse struct {
	Screen    string `json:"screen"`    // "home", "product", "not_found"
	ProductID string `json:"product_id"` // set when screen == "product"
}

// ResolveScreenParams is the request for ResolveScreen.
type ResolveScreenParams struct {
	Path string `query:"path"` // e.g. "/" or "/products/abc-123"
}

// ResolveScreen resolves a storefront path to a screen type and params (server-driven UI).
// The client calls this first, then fetches data and renders the matching template.
//
//encore:api public method=GET path=/storefront/shops/:shopID/screens/resolve
func (s *Service) ResolveScreen(ctx context.Context, shopID string, params *ResolveScreenParams) (*ResolveScreenResponse, error) {
	path := params.Path
	if path == "" {
		path = "/"
	}
	if path == "" || path == "/" {
		return &ResolveScreenResponse{Screen: "home"}, nil
	}
	path = strings.TrimPrefix(path, "/")
	path = strings.TrimSuffix(path, "/")
	parts := strings.SplitN(path, "/", 3)
	if len(parts) >= 2 && parts[0] == "products" && parts[1] != "" {
		return &ResolveScreenResponse{Screen: "product", ProductID: parts[1]}, nil
	}
	return &ResolveScreenResponse{Screen: "not_found"}, nil
}

// ScreenMeta describes a known screen for sitemap/SEO.
type ScreenMeta struct {
	Path  string `json:"path"`
	Screen string `json:"screen"`
}

// ListScreensResponse returns all known screens for a shop (for sitemap, etc.).
type ListScreensResponse struct {
	Screens []ScreenMeta `json:"screens"`
}

// ListScreens returns the list of known storefront screens for a shop.
// Today we only have home + product pages; product IDs come from products API.
//
//encore:api public method=GET path=/storefront/shops/:shopID/screens
func (s *Service) ListScreens(ctx context.Context, shopID string) (*ListScreensResponse, error) {
	return &ListScreensResponse{
		Screens: []ScreenMeta{
			{Path: "/", Screen: "home"},
			{Path: "/products/:id", Screen: "product"},
		},
	}, nil
}
