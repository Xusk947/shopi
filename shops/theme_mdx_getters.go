package shops

import (
	"context"
	"errors"

	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
)

// GetThemePage returns a specific page by theme name and route.
// It is a standalone function to be callable from other services without Encore generation.
func GetThemePage(ctx context.Context, name string, route string) (*ThemePage, error) {
	if svc == nil {
		return nil, errors.New("shops service not initialized")
	}
	// Re-implement logic using svc.db
	themeID, err := svc.themeIDByName(ctx, name)
	if err != nil {
		return nil, err
	}
	var p ThemePage
	err = svc.db.QueryRow(ctx, `
		SELECT id, theme_id, route, name, mdx_body, created_at, updated_at
		FROM theme_pages
		WHERE theme_id = $1 AND route = $2
	`, themeID, route).Scan(&p.ID, &p.ThemeID, &p.Route, &p.Name, &p.MdxBody, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return nil, &errs.Error{Code: errs.NotFound, Message: "page not found"}
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get theme page")
	}
	return &p, nil
}

// GetThemeComponent returns a specific component by theme name and key.
// It is a standalone function to be callable from other services without Encore generation.
func GetThemeComponent(ctx context.Context, name string, componentKey string) (*ThemeComponent, error) {
	if svc == nil {
		return nil, errors.New("shops service not initialized")
	}
	themeID, err := svc.themeIDByName(ctx, name)
	if err != nil {
		return nil, err
	}
	var c ThemeComponent
	err = svc.db.QueryRow(ctx, `
		SELECT id, theme_id, component_key, mdx_body, created_at, updated_at
		FROM theme_components
		WHERE theme_id = $1 AND component_key = $2
	`, themeID, componentKey).Scan(&c.ID, &c.ThemeID, &c.ComponentKey, &c.MdxBody, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return nil, &errs.Error{Code: errs.NotFound, Message: "component not found"}
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get theme component")
	}
	return &c, nil
}
