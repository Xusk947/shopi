package themes

import (
	"context"
	"encoding/json"
	"time"

	"encore.app/themes/models"
	"encore.app/themes/ui/templates"

	"encore.dev/beta/errs"
	"github.com/google/uuid"
)

// SeedDefaultTheme creates the initial components for a new theme
func (s *Service) SeedDefaultTheme(ctx context.Context, themeID string) error {
	// Seed Components
	comps := []CreateComponentParams{
		{
			ComponentName: "Product Collection",
			ComponentType: "product-grid",
			Config:        json.RawMessage(`{"description": "A collection of products displayed in a grid"}`),
			Template:      templates.ProductGridTemplate,
			Schema:        templates.ProductGridSchema,
			SortOrder:     0,
		},
		{
			ComponentName: "Hero Section",
			ComponentType: "hero",
			Config:        json.RawMessage(`{"description": "A full-width hero section with title, subtitle, and CTA"}`),
			Template:      templates.HeroTemplate,
			Schema:        templates.HeroSchema,
			SortOrder:     1,
		},
		{
			ComponentName: "Header",
			ComponentType: "header",
			Config:        json.RawMessage(`{"description": "Site header with logo and navigation"}`),
			Template:      templates.HeaderTemplate,
			Schema:        templates.HeaderSchema,
			SortOrder:     0,
		},
		{
			ComponentName: "Footer",
			ComponentType: "footer",
			Config:        json.RawMessage(`{"description": "Site footer with copyright and links"}`),
			Template:      templates.FooterTemplate,
			Schema:        templates.FooterSchema,
			SortOrder:     99,
		},
		{
			ComponentName: "Rich Text",
			ComponentType: "text-block",
			Config:        json.RawMessage(`{"description": "A section for displaying text content"}`),
			Template:      templates.TextTemplate,
			Schema:        templates.TextSchema,
			SortOrder:     2,
		},
		{
			ComponentName: "Newsletter",
			ComponentType: "newsletter",
			Config:        json.RawMessage(`{"description": "Email subscription form"}`),
			Template:      templates.NewsletterTemplate,
			Schema:        templates.NewsletterSchema,
			SortOrder:     3,
		},
	}

	for _, c := range comps {
		// Ensure non-nil optional fields
		if c.Styles == nil {
			c.Styles = json.RawMessage("{}")
		}
		if c.Variants == nil {
			c.Variants = json.RawMessage("[]")
		}
		if c.DefaultProps == nil {
			c.DefaultProps = json.RawMessage("{}")
		}

		_, err := s.CreateComponent(ctx, themeID, &c)
		if err != nil {
			return err // Propagate error
		}
	}

	// Create default layout with header and footer
	if err := s.createDefaultLayout(ctx, themeID); err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to create default layout")
	}

	return nil
}

// createDefaultShopTheme creates a new default theme for a shop
func (s *Service) createDefaultShopTheme(ctx context.Context, shopID string) (*models.ShopTheme, *models.Theme, *models.ThemeGlobals, error) {
	themeName := "Default Theme"
	description := "Auto-generated default theme"
	createResp, err := s.CreateTheme(ctx, &CreateThemeParams{
		Name:        themeName,
		Description: &description,
		Version:     "1.0.0",
	})
	if err != nil {
		return nil, nil, nil, err
	}

	// Assign and activate it
	_, err = s.AssignThemeToShop(ctx, &AssignThemeToShopParams{
		ShopID:  shopID,
		ThemeID: createResp.Theme.ID,
	})
	if err != nil {
		return nil, nil, nil, err
	}

	activated, err := s.ActivateTheme(ctx, &ActivateThemeParams{
		ShopID:  shopID,
		ThemeID: createResp.Theme.ID,
	})
	if err != nil {
		return nil, nil, nil, err
	}

	return activated, createResp.Theme, createResp.Globals, nil
}

// seedShopPages creates the standard pages (Home, Catalog, About) for a new shop theme
func (s *Service) seedShopPages(ctx context.Context, themeID string) error {
	// Helper to add component
	addComponent := func(pageID, componentID, section string, order int, props *json.RawMessage) {
		if componentID == "" {
			return
		}
		p := &AddComponentToPageParams{
			PageID:      pageID,
			ComponentID: componentID,
			Section:     section,
			SortOrder:   order,
		}
		if props != nil {
			p.Props = props
		}
		_, _ = s.AddComponentToPage(ctx, pageID, p)
	}

	// Fetch components
	compsResp, err := s.ListComponents(ctx, themeID)
	if err != nil {
		return err
	}

	// Map components by type for easy access
	compsByType := make(map[string]*models.ThemeComponent)
	for i := range compsResp.Components {
		compsByType[compsResp.Components[i].ComponentType] = &compsResp.Components[i]
	}

	// 1. Home Page
	homePage, err := s.CreatePage(ctx, themeID, &CreatePageParams{
		Route:     "/",
		Title:     "Home",
		IsDynamic: false,
		SortOrder: 0,
	})
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to create default home page")
	}

	if c, ok := compsByType["header"]; ok {
		addComponent(homePage.ID, c.ID, "header", 0, nil)
	}
	if c, ok := compsByType["hero"]; ok {
		addComponent(homePage.ID, c.ID, "hero", 0, nil)
	}
	if c, ok := compsByType["text-block"]; ok {
		addComponent(homePage.ID, c.ID, "main", 0, nil)
	}
	if c, ok := compsByType["product-grid"]; ok {
		props := json.RawMessage(`{"title": "Featured Products", "dataSource": "top-products"}`)
		addComponent(homePage.ID, c.ID, "main", 1, &props)
	}
	if c, ok := compsByType["newsletter"]; ok {
		addComponent(homePage.ID, c.ID, "footer", 0, nil)
	}
	if c, ok := compsByType["footer"]; ok {
		addComponent(homePage.ID, c.ID, "footer", 1, nil)
	}

	// 2. Catalog Page
	catalogPage, _ := s.CreatePage(ctx, themeID, &CreatePageParams{
		Route:     "/products",
		Title:     "Catalog",
		IsDynamic: false,
		SortOrder: 1,
	})
	if catalogPage != nil {
		if c, ok := compsByType["header"]; ok {
			addComponent(catalogPage.ID, c.ID, "header", 0, nil)
		}
		if c, ok := compsByType["product-grid"]; ok {
			props := json.RawMessage(`{"title": "All Products", "dataSource": "all-products", "columns": 3}`)
			addComponent(catalogPage.ID, c.ID, "main", 0, &props)
		}
		if c, ok := compsByType["footer"]; ok {
			addComponent(catalogPage.ID, c.ID, "footer", 0, nil)
		}
	}

	// 3. About Page
	aboutPage, _ := s.CreatePage(ctx, themeID, &CreatePageParams{
		Route:     "/about",
		Title:     "About Us",
		IsDynamic: false,
		SortOrder: 2,
	})
	if aboutPage != nil {
		if c, ok := compsByType["header"]; ok {
			addComponent(aboutPage.ID, c.ID, "header", 0, nil)
		}
		if c, ok := compsByType["text-block"]; ok {
			props := json.RawMessage(`{"heading": "Our Story", "content": "We started with a simple idea: to bring the best products to the world.", "alignment": "left"}`)
			addComponent(aboutPage.ID, c.ID, "main", 0, &props)
		}
		if c, ok := compsByType["newsletter"]; ok {
			addComponent(aboutPage.ID, c.ID, "footer", 0, nil)
		}
		if c, ok := compsByType["footer"]; ok {
			addComponent(aboutPage.ID, c.ID, "footer", 1, nil)
		}
	}

	return nil
}

// createThemeGlobals creates the initial globals record
func (s *Service) createThemeGlobals(ctx context.Context, themeID string) (*models.ThemeGlobals, error) {
	globalsID := uuid.New().String()

	colorsJSON, _ := json.Marshal(DefaultColors)
	typographyJSON, _ := json.Marshal(DefaultTypography)
	spacingJSON, _ := json.Marshal(DefaultSpacing)
	bordersJSON, _ := json.Marshal(DefaultBorders)
	shadowsJSON, _ := json.Marshal(DefaultShadows)

	globals := &models.ThemeGlobals{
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

	_, err := s.db.Exec(ctx, `
		INSERT INTO theme_globals (id, theme_id, colors, typography, spacing, borders, shadows, other_styles, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, globals.ID, globals.ThemeID, globals.Colors, globals.Typography, globals.Spacing, globals.Borders, globals.Shadows, globals.OtherStyles, globals.CreatedAt, globals.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to create theme globals")
	}

	return globals, nil
}

// createDefaultLayout creates a default layout with header and footer components
func (s *Service) createDefaultLayout(ctx context.Context, themeID string) error {
	// Fetch header and footer components
	compsResp, err := s.ListComponents(ctx, themeID)
	if err != nil {
		return err
	}

	// Find header and footer component IDs
	var headerCompID, footerCompID string
	for _, c := range compsResp.Components {
		switch c.ComponentType {
		case "header":
			headerCompID = c.ID
		case "footer":
			footerCompID = c.ID
		}
	}

	// Build header_components and footer_components arrays
	headerComponents := json.RawMessage("[]")
	footerComponents := json.RawMessage("[]")

	if headerCompID != "" {
		headerComponents, _ = json.Marshal([]string{headerCompID})
	}
	if footerCompID != "" {
		footerComponents, _ = json.Marshal([]string{footerCompID})
	}

	// Create default layout
	_, err = s.CreateLayout(ctx, themeID, &CreateLayoutParams{
		Name:             "default",
		IsDefault:        true,
		HeaderComponents: &headerComponents,
		FooterComponents: &footerComponents,
	})
	if err != nil {
		return err
	}

	return nil
}
