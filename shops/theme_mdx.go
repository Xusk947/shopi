package shops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"encore.app/events"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

// ThemeRecord is a named theme (e.g. "nike") with visual settings.
type ThemeRecord struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	PrimaryColor    string    `json:"primary_color"`
	BackgroundColor string    `json:"background_color"`
	AccentColor     string    `json:"accent_color"`
	TextColor       string    `json:"text_color"`
	TextMutedColor  string    `json:"text_muted_color"`
	FontHeading     string    `json:"font_heading"`
	FontBody        string    `json:"font_body"`
	HeaderStyle     string    `json:"header_style"`
	BorderRadius    string    `json:"border_radius"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ThemePage is one MDX page (route + body).
type ThemePage struct {
	ID        string    `json:"id"`
	ThemeID   string    `json:"theme_id"`
	Route     string    `json:"route"`
	Name      *string   `json:"name,omitempty"`
	MdxBody   string    `json:"mdx_body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ThemeComponent is one MDX component (key + body), e.g. "shop/header".
type ThemeComponent struct {
	ID           string    `json:"id"`
	ThemeID      string    `json:"theme_id"`
	ComponentKey string    `json:"component_key"`
	MdxBody      string    `json:"mdx_body"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ThemeFull is theme + all pages + all components (for storefront).
type ThemeFull struct {
	Theme      ThemeRecord      `json:"theme"`
	Pages      []ThemePage      `json:"pages"`
	Components []ThemeComponent `json:"components"`
}

// ImportThemeParams imports a theme from MDX (e.g. from folder themes/nike).
type ImportThemeParams struct {
	Name       string                     `json:"name"`
	Visual     *ThemeVisualParams         `json:"visual,omitempty"`
	Pages      []ImportThemePageItem      `json:"pages"`
	Components []ImportThemeComponentItem `json:"components"`
}

type ThemeVisualParams struct {
	PrimaryColor    *string `json:"primary_color,omitempty"`
	BackgroundColor *string `json:"background_color,omitempty"`
	AccentColor     *string `json:"accent_color,omitempty"`
	TextColor       *string `json:"text_color,omitempty"`
	TextMutedColor  *string `json:"text_muted_color,omitempty"`
	FontHeading     *string `json:"font_heading,omitempty"`
	FontBody        *string `json:"font_body,omitempty"`
	HeaderStyle     *string `json:"header_style,omitempty"`
	BorderRadius    *string `json:"border_radius,omitempty"`
}

type ImportThemePageItem struct {
	Route   string `json:"route"`
	Name    string `json:"name,omitempty"`
	MdxBody string `json:"mdx_body"`
}

type ImportThemeComponentItem struct {
	ComponentKey string `json:"component_key"`
	MdxBody      string `json:"mdx_body"`
}

// ImportTheme creates or replaces a theme by name. Auth required. Used to seed "nike" from MDX files.
//
//encore:api auth method=POST path=/admin/themes/import
func (s *Service) ImportTheme(ctx context.Context, params *ImportThemeParams) (*ThemeRecord, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	return s.importThemeInternal(ctx, params)
}

// importThemeInternal implements the import logic and is used both by the public
// ImportTheme API and by internal bootstrapping from disk.
func (s *Service) importThemeInternal(ctx context.Context, params *ImportThemeParams) (*ThemeRecord, error) {
	if params == nil || params.Name == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "name is required"}
	}

	now := time.Now()
	primary := "#111111"
	background := "#ffffff"
	accent := "#757575"
	textColor := "#111111"
	textMuted := "#757575"
	fontHeading := "Helvetica Neue, Arial, sans-serif"
	fontBody := "Helvetica Neue, Arial, sans-serif"
	headerStyle := "nike"
	borderRadius := "0"
	if params.Visual != nil {
		if params.Visual.PrimaryColor != nil {
			primary = *params.Visual.PrimaryColor
		}
		if params.Visual.BackgroundColor != nil {
			background = *params.Visual.BackgroundColor
		}
		if params.Visual.AccentColor != nil {
			accent = *params.Visual.AccentColor
		}
		if params.Visual.TextColor != nil {
			textColor = *params.Visual.TextColor
		}
		if params.Visual.TextMutedColor != nil {
			textMuted = *params.Visual.TextMutedColor
		}
		if params.Visual.FontHeading != nil {
			fontHeading = *params.Visual.FontHeading
		}
		if params.Visual.FontBody != nil {
			fontBody = *params.Visual.FontBody
		}
		if params.Visual.HeaderStyle != nil {
			headerStyle = *params.Visual.HeaderStyle
		}
		if params.Visual.BorderRadius != nil {
			borderRadius = *params.Visual.BorderRadius
		}
	}

	var themeID string
	err := s.db.QueryRow(ctx, `SELECT id FROM themes WHERE name = $1`, params.Name).Scan(&themeID)
	if err != nil && !errors.Is(err, sqldb.ErrNoRows) {
		return nil, errs.WrapCode(err, errs.Internal, "failed to lookup theme")
	}

	if errors.Is(err, sqldb.ErrNoRows) {
		themeID = uuid.New().String()
		_, err = s.db.Exec(ctx, `
			INSERT INTO themes (id, name, primary_color, background_color, accent_color, text_color, text_muted_color, font_heading, font_body, header_style, border_radius, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12)
		`, themeID, params.Name, primary, background, accent, textColor, textMuted, fontHeading, fontBody, headerStyle, borderRadius, now)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to create theme")
		}
	} else {
		_, err = s.db.Exec(ctx, `
			UPDATE themes SET primary_color=$2, background_color=$3, accent_color=$4, text_color=$5, text_muted_color=$6, font_heading=$7, font_body=$8, header_style=$9, border_radius=$10, updated_at=$11 WHERE id=$1
		`, themeID, primary, background, accent, textColor, textMuted, fontHeading, fontBody, headerStyle, borderRadius, now)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to update theme")
		}
		_, _ = s.db.Exec(ctx, `DELETE FROM theme_pages WHERE theme_id = $1`, themeID)
		_, _ = s.db.Exec(ctx, `DELETE FROM theme_components WHERE theme_id = $1`, themeID)
		_, _ = s.db.Exec(ctx, `DELETE FROM theme_translations WHERE theme_id = $1`, themeID)
	}

	for _, p := range params.Pages {
		_, err = s.db.Exec(ctx, `
			INSERT INTO theme_pages (id, theme_id, route, name, mdx_body, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, NULLIF($3,''), $4, $5, $5)
		`, themeID, p.Route, p.Name, p.MdxBody, now)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to insert theme page")
		}
	}
	for _, c := range params.Components {
		_, err = s.db.Exec(ctx, `
			INSERT INTO theme_components (id, theme_id, component_key, mdx_body, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $4)
		`, themeID, c.ComponentKey, c.MdxBody, now)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to insert theme component")
		}
	}

	return s.getThemeByID(ctx, themeID)
}

// CloneThemeForShop creates a copy of the source theme (e.g. "nike") and returns
// the new theme's ID. The new theme is named "shop-{shopID}" so each shop has its
// own theme in the DB; edits to pages/components/translations then affect only that shop.
func (s *Service) CloneThemeForShop(ctx context.Context, sourceThemeName, shopID string) (string, error) {
	if err := s.EnsureDefaultThemes(ctx); err != nil {
		return "", err
	}
	sourceID, err := s.themeIDByName(ctx, sourceThemeName)
	if err != nil {
		return "", err
	}
	var t ThemeRecord
	err = s.db.QueryRow(ctx, `
		SELECT id, name, primary_color, background_color, accent_color, text_color, text_muted_color, font_heading, font_body, header_style, border_radius, created_at, updated_at
		FROM themes WHERE id = $1
	`, sourceID).Scan(&t.ID, &t.Name, &t.PrimaryColor, &t.BackgroundColor, &t.AccentColor, &t.TextColor, &t.TextMutedColor, &t.FontHeading, &t.FontBody, &t.HeaderStyle, &t.BorderRadius, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to get source theme")
	}
	now := time.Now()
	newID := uuid.New().String()
	newName := "shop-" + shopID
	_, err = s.db.Exec(ctx, `
		INSERT INTO themes (id, name, primary_color, background_color, accent_color, text_color, text_muted_color, font_heading, font_body, header_style, border_radius, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12)
	`, newID, newName, t.PrimaryColor, t.BackgroundColor, t.AccentColor, t.TextColor, t.TextMutedColor, t.FontHeading, t.FontBody, t.HeaderStyle, t.BorderRadius, now)
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to create theme copy")
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_pages (id, theme_id, route, name, mdx_body, created_at, updated_at)
		SELECT gen_random_uuid(), $1, route, name, mdx_body, $2, $2 FROM theme_pages WHERE theme_id = $3
	`, newID, now, sourceID)
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to copy theme pages")
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_components (id, theme_id, component_key, mdx_body, created_at, updated_at)
		SELECT gen_random_uuid(), $1, component_key, mdx_body, $2, $2 FROM theme_components WHERE theme_id = $3
	`, newID, now, sourceID)
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to copy theme components")
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_translations (theme_id, locale, key, value, created_at, updated_at)
		SELECT $1, locale, key, value, NOW(), NOW() FROM theme_translations WHERE theme_id = $2
	`, newID, sourceID)
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to copy theme translations")
	}
	return newID, nil
}

// ResetShopToTheme overwrites the shop's theme with the given template: refreshes
// the template from disk (themes/{targetName}/) when present, then copies its
// pages, components and visual settings into the shop's theme. Auth required; caller must own the shop.
//
//encore:api auth method=POST path=/shops/:shopID/reset-theme
func (s *Service) ResetShopToTheme(ctx context.Context, shopID string, params *ResetShopToThemeParams) error {
	uid, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	var shopThemeID *string
	var shopUserID string
	err := s.db.QueryRow(ctx, `SELECT theme_id, user_id FROM shops WHERE id = $1`, shopID).Scan(&shopThemeID, &shopUserID)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return &errs.Error{Code: errs.NotFound, Message: "shop not found"}
		}
		return errs.WrapCode(err, errs.Internal, "failed to get shop")
	}
	if shopUserID != string(uid) {
		return &errs.Error{Code: errs.PermissionDenied, Message: "not the shop owner"}
	}
	if shopThemeID == nil || *shopThemeID == "" {
		return &errs.Error{Code: errs.InvalidArgument, Message: "shop has no theme"}
	}
	if params == nil || params.ThemeName == "" {
		return &errs.Error{Code: errs.InvalidArgument, Message: "theme_name required"}
	}
	targetName := params.ThemeName

	_ = s.refreshThemeFromDisk(ctx, targetName)
	full, err := s.GetThemeFull(ctx, targetName)
	if err != nil {
		return err
	}

	now := time.Now()
	_, _ = s.db.Exec(ctx, `DELETE FROM theme_pages WHERE theme_id = $1`, *shopThemeID)
	_, _ = s.db.Exec(ctx, `DELETE FROM theme_components WHERE theme_id = $1`, *shopThemeID)
	for _, p := range full.Pages {
		_, _ = s.db.Exec(ctx, `
			INSERT INTO theme_pages (id, theme_id, route, name, mdx_body, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, NULLIF($3,''), $4, $5, $5)
		`, *shopThemeID, p.Route, p.Name, p.MdxBody, now)
	}
	for _, c := range full.Components {
		_, _ = s.db.Exec(ctx, `
			INSERT INTO theme_components (id, theme_id, component_key, mdx_body, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $4)
		`, *shopThemeID, c.ComponentKey, c.MdxBody, now)
	}

	tr := &full.Theme
	_, err = s.UpdateTheme(ctx, shopID, &UpdateThemeParams{
		PrimaryColor:    &tr.PrimaryColor,
		BackgroundColor: &tr.BackgroundColor,
		AccentColor:     &tr.AccentColor,
		TextColor:       &tr.TextColor,
		TextMutedColor:  &tr.TextMutedColor,
		FontHeading:     &tr.FontHeading,
		FontBody:        &tr.FontBody,
		HeaderStyle:     &tr.HeaderStyle,
		BorderRadius:    &tr.BorderRadius,
	})
	if err != nil {
		return err
	}
	return nil
}

type ResetShopToThemeParams struct {
	ThemeName string `json:"theme_name"`
}

// RefreshThemeFromDiskParams is the body for RefreshThemeFromDisk.
type RefreshThemeFromDiskParams struct {
	ThemeName string `json:"theme_name"`
}

// RefreshThemeFromDisk re-reads a theme from themes/{theme_name}/ on disk and
// overwrites that theme in the DB. Auth required. Returns NotFound if the directory does not exist.
//
//encore:api auth method=POST path=/admin/refresh-theme-from-disk
func (s *Service) RefreshThemeFromDisk(ctx context.Context, params *RefreshThemeFromDiskParams) error {
	if _, ok := auth.UserID(); !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	if params == nil || params.ThemeName == "" {
		return &errs.Error{Code: errs.InvalidArgument, Message: "theme_name required"}
	}
	return s.refreshThemeFromDisk(ctx, params.ThemeName)
}

// refreshThemeFromDisk loads a theme from disk (themes/{name}/) and overwrites it in the DB.
func (s *Service) refreshThemeFromDisk(ctx context.Context, themeName string) error {
	pages, components, themeDir, err := loadThemeFromDisk(themeName)
	if err != nil {
		return err
	}
	themeRec, err := s.importThemeInternal(ctx, &ImportThemeParams{
		Name:       themeName,
		Pages:      pages,
		Components: components,
	})
	if err != nil {
		return err
	}
	return s.importThemeTranslationsFromDisk(ctx, themeRec.ID, themeDir)
}

// loadThemeFromDisk reads pages and components from themes/{themeName}/. Returns (pages, components, themeDir, nil)
// or error if the directory does not exist or read fails. Route is taken from frontmatter or defaults to "/"+filename.
func loadThemeFromDisk(themeName string) (pages []ImportThemePageItem, components []ImportThemeComponentItem, themeDir string, err error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, nil, "", errs.WrapCode(err, errs.Internal, "failed to determine working directory")
	}
	themeDir = filepath.Join(root, "themes", themeName)
	st, err := os.Stat(themeDir)
	if err != nil {
		return nil, nil, "", &errs.Error{Code: errs.NotFound, Message: "theme directory not found: themes/" + themeName}
	}
	if !st.IsDir() {
		return nil, nil, "", &errs.Error{Code: errs.NotFound, Message: "theme path is not a directory: themes/" + themeName}
	}

	pagesDir := filepath.Join(themeDir, "pages")
	if entries, err := os.ReadDir(pagesDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".mdx") {
				continue
			}
			fullPath := filepath.Join(pagesDir, e.Name())
			content, err := os.ReadFile(fullPath)
			if err != nil {
				return nil, nil, "", errs.WrapCode(err, errs.Internal, "failed to read page")
			}
			body := string(content)
			route := parseRouteFromFrontmatter(body)
			key := strings.TrimSuffix(e.Name(), ".mdx")
			if route == "" {
				route = "/" + key
			}
			pages = append(pages, ImportThemePageItem{
				Route:   route,
				Name:    key,
				MdxBody: body,
			})
		}
	}

	componentsDir := filepath.Join(themeDir, "components")
	_ = filepath.WalkDir(componentsDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".mdx") {
			return nil
		}
		rel, _ := filepath.Rel(componentsDir, path)
		key := strings.TrimSuffix(filepath.ToSlash(rel), ".mdx")
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			err = errs.WrapCode(readErr, errs.Internal, "failed to read component")
			return err
		}
		components = append(components, ImportThemeComponentItem{
			ComponentKey: key,
			MdxBody:      string(content),
		})
		return nil
	})
	if err != nil {
		return nil, nil, "", err
	}
	return pages, components, themeDir, nil
}

// EnsureDefaultThemes ensures that built-in themes (like "nike") exist. It only
// imports from disk when the theme is missing (first-time bootstrap). If the
// theme already exists, it is left unchanged so that edits are not overwritten.
func (s *Service) EnsureDefaultThemes(ctx context.Context) error {
	const defaultTheme = "nike"
	_, err := s.themeIDByName(ctx, defaultTheme)
	if err == nil {
		return nil
	}
	var e *errs.Error
	if errors.As(err, &e) && e.Code == errs.NotFound {
		return s.refreshThemeFromDisk(ctx, defaultTheme)
	}
	return err
}

// parseRouteFromFrontmatter extracts `route: ...` from a frontmatter block if present.
func parseRouteFromFrontmatter(content string) string {
	frontmatterRe := regexp.MustCompile(`(?m)^---\r?\n([\s\S]*?)\r?\n---\r?\n?`)
	m := frontmatterRe.FindStringSubmatch(content)
	if len(m) < 2 {
		return ""
	}
	block := m[1]
	routeRe := regexp.MustCompile(`(?m)^route:\s*["']?([^"'\n]+)["']?\s*$`)
	rm := routeRe.FindStringSubmatch(block)
	if len(rm) < 2 {
		return ""
	}
	return strings.TrimSpace(rm[1])
}

// parseDataFromFrontmatter extracts the value of "data: [...]" from a frontmatter block.
// Returns empty string if not found (caller can use default).
func parseDataFromFrontmatter(frontmatterBlock string) string {
	dataRe := regexp.MustCompile(`(?m)^data:\s*\[([^\]]*)\]\s*$`)
	m := dataRe.FindStringSubmatch(frontmatterBlock)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// ensureRouteFrontmatter normalizes an MDX body so that it always starts
// with a frontmatter block that declares the given route and a data array.
// Any existing frontmatter is stripped first. The data array is preserved from
// the original frontmatter if present; otherwise defaults to [shop].
func ensureRouteFrontmatter(route string, body string) string {
	frontmatterRe := regexp.MustCompile(`(?m)^---\r?\n([\s\S]*?)\r?\n---\r?\n?`)
	sub := frontmatterRe.FindStringSubmatch(body)
	var dataLine string
	if len(sub) >= 2 {
		dataLine = parseDataFromFrontmatter(sub[1])
	}
	if dataLine == "" {
		dataLine = "shop"
	}
	stripped := frontmatterRe.ReplaceAllString(body, "")
	stripped = strings.TrimLeft(stripped, "\n")
	return fmt.Sprintf(`---
route: %s
data: [%s]
---

%s`, route, dataLine, stripped)
}

// GetThemeFull returns theme by name with all pages and components (for storefront).
//
//encore:api public method=GET path=/themes/:name/full
func (s *Service) GetThemeFull(ctx context.Context, name string) (*ThemeFull, error) {
	var t ThemeRecord
	err := s.db.QueryRow(ctx, `
		SELECT id, name, primary_color, background_color, accent_color, text_color, text_muted_color, font_heading, font_body, header_style, border_radius, created_at, updated_at
		FROM themes WHERE name = $1
	`, name).Scan(&t.ID, &t.Name, &t.PrimaryColor, &t.BackgroundColor, &t.AccentColor, &t.TextColor, &t.TextMutedColor, &t.FontHeading, &t.FontBody, &t.HeaderStyle, &t.BorderRadius, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return nil, &errs.Error{Code: errs.NotFound, Message: "theme not found"}
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get theme")
	}

	pages, err := s.listThemePages(ctx, t.ID)
	if err != nil {
		return nil, err
	}
	components, err := s.listThemeComponents(ctx, t.ID)
	if err != nil {
		return nil, err
	}
	return &ThemeFull{Theme: t, Pages: pages, Components: components}, nil
}

// GetShopThemeFull returns the active theme for a shop with all pages and components.
// If the shop has no explicit theme assigned, we fall back to the default "nike" theme.
//
//encore:api public method=GET path=/shops/:shopID/theme-full
func (s *Service) GetShopThemeFull(ctx context.Context, shopID string) (*ThemeFull, error) {
	themeName, err := s.activeThemeNameForShop(ctx, shopID)
	if err != nil {
		return nil, err
	}
	return s.GetThemeFull(ctx, themeName)
}

// activeThemeNameForShop returns the name of the active theme for a shop.
// If the shop exists but has no theme assigned, it returns "nike" as a default.
func (s *Service) activeThemeNameForShop(ctx context.Context, shopID string) (string, error) {
	var themeName string
	err := s.db.QueryRow(ctx, `
		SELECT t.name
		FROM shops s
		JOIN themes t ON s.theme_id = t.id
		WHERE s.id = $1
	`, shopID).Scan(&themeName)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			// Ensure the shop exists; if not, return 404.
			var exists bool
			errChk := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shops WHERE id = $1)`, shopID).Scan(&exists)
			if errChk != nil {
				return "", errs.WrapCode(errChk, errs.Internal, "failed to check shop existence")
			}
			if !exists {
				return "", &errs.Error{Code: errs.NotFound, Message: "shop not found"}
			}
			// Shop exists but has no theme set: fall back to default template name.
			return "nike", nil
		}
		return "", errs.WrapCode(err, errs.Internal, "failed to get shop theme")
	}
	return themeName, nil
}

// ListThemes returns template theme names (e.g. "nike"). Per-shop clones (name like "shop-%") are excluded so the theme picker only shows templates.
//
//encore:api public method=GET path=/themes
func (s *Service) ListThemes(ctx context.Context) (*ListThemesResponse, error) {
	if err := s.EnsureDefaultThemes(ctx); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT id, name FROM themes WHERE name NOT LIKE 'shop-%' ORDER BY name`)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list themes")
	}
	defer rows.Close()
	var list []ThemeRecord
	for rows.Next() {
		var t ThemeRecord
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan theme")
		}
		list = append(list, t)
	}
	return &ListThemesResponse{Themes: list}, nil
}

type ListThemesResponse struct {
	Themes []ThemeRecord `json:"themes"`
}

// GetShopThemeName returns the active theme name for a shop (e.g. "nike"). Caller must own the shop.
//
//encore:api auth method=GET path=/shops/:shopID/theme-name
func (s *Service) GetShopThemeName(ctx context.Context, shopID string) (*ThemeNameResponse, error) {
	uid, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	var shopUserID string
	err := s.db.QueryRow(ctx, `SELECT user_id FROM shops WHERE id = $1`, shopID).Scan(&shopUserID)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return nil, &errs.Error{Code: errs.NotFound, Message: "shop not found"}
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get shop")
	}
	if shopUserID != string(uid) {
		return nil, &errs.Error{Code: errs.PermissionDenied, Message: "not the shop owner"}
	}
	themeName, err := s.activeThemeNameForShop(ctx, shopID)
	if err != nil {
		return nil, err
	}
	return &ThemeNameResponse{ThemeName: themeName}, nil
}

type ThemeNameResponse struct {
	ThemeName string `json:"theme_name"`
}

// SetShopTheme sets the theme for a shop (by theme name). Caller must own the shop.
//
//encore:api auth method=PUT path=/shops/:shopID/theme-name
func (s *Service) SetShopTheme(ctx context.Context, shopID string, params *SetShopThemeParams) (*Shop, error) {
	uid, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	var shopUserID string
	err := s.db.QueryRow(ctx, `SELECT user_id FROM shops WHERE id = $1`, shopID).Scan(&shopUserID)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return nil, &errs.Error{Code: errs.NotFound, Message: "shop not found"}
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to get shop")
	}
	if shopUserID != string(uid) {
		return nil, &errs.Error{Code: errs.PermissionDenied, Message: "not the shop owner"}
	}
	var themeID *string
	if params != nil && params.ThemeName != "" {
		var tid string
		err = s.db.QueryRow(ctx, `SELECT id FROM themes WHERE name = $1`, params.ThemeName).Scan(&tid)
		if err != nil {
			if errors.Is(err, sqldb.ErrNoRows) {
				return nil, &errs.Error{Code: errs.NotFound, Message: "theme not found"}
			}
			return nil, errs.WrapCode(err, errs.Internal, "failed to get theme")
		}
		themeID = &tid
	}
	_, err = s.db.Exec(ctx, `UPDATE shops SET theme_id = $2, updated_at = NOW() WHERE id = $1`, shopID, themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to set shop theme")
	}
	return s.GetShop(ctx, shopID)
}

type SetShopThemeParams struct {
	ThemeName string `json:"theme_name"`
}

// AddThemePage adds a page to a theme (e.g. user adds /about). Auth: theme must exist; we allow any authenticated user for now.
//
//encore:api auth method=POST path=/themes/:name/pages
func (s *Service) AddThemePage(ctx context.Context, name string, params *AddThemePageParams) (*ThemePage, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	themeID, err := s.themeIDByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if params == nil || params.Route == "" || params.MdxBody == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "route and mdx_body required"}
	}
	now := time.Now()
	var nameVal *string
	if params.Name != "" {
		nameVal = &params.Name
	}
	body := ensureRouteFrontmatter(params.Route, params.MdxBody)
	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_pages (id, theme_id, route, name, mdx_body, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $5)
	`, themeID, params.Route, nameVal, body, now)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to add theme page")
	}
	var p ThemePage
	err = s.db.QueryRow(ctx, `SELECT id, theme_id, route, name, mdx_body, created_at, updated_at FROM theme_pages WHERE theme_id = $1 AND route = $2`, themeID, params.Route).Scan(&p.ID, &p.ThemeID, &p.Route, &p.Name, &p.MdxBody, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to get added page")
	}
	s.publishThemePageUpdated(ctx, themeID, params.Route, p.MdxBody)
	return &p, nil
}

type AddThemePageParams struct {
	Route   string `json:"route"`
	Name    string `json:"name,omitempty"`
	MdxBody string `json:"mdx_body"`
}

// UpdateThemePage updates a theme page by route (route in body).
//
//encore:api auth method=PUT path=/themes/:name/pages
func (s *Service) UpdateThemePage(ctx context.Context, name string, params *UpdateThemePageParams) (*ThemePage, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	themeID, err := s.themeIDByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if params == nil || params.Route == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "route required"}
	}
	now := time.Now()
	if params.MdxBody == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "mdx_body required"}
	}

	body := ensureRouteFrontmatter(params.Route, params.MdxBody)

	// Avoid persisting AI tool names (e.g. "get_theme_page") as page display name.
	displayName := params.Name
	if displayName == "" || isThemeToolName(displayName) {
		displayName = pageDisplayNameFromRoute(params.Route)
	}

	// Upsert by (theme_id, route) so we can both update existing pages and
	// create new ones when editing from the dashboard.
	var p ThemePage
	err = s.db.QueryRow(ctx, `
		INSERT INTO theme_pages (id, theme_id, route, name, mdx_body, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, NULLIF($3,''), $4, $5, $5)
		ON CONFLICT (theme_id, route) DO UPDATE SET
			name = EXCLUDED.name,
			mdx_body = EXCLUDED.mdx_body,
			updated_at = EXCLUDED.updated_at
		RETURNING id, theme_id, route, name, mdx_body, created_at, updated_at
	`, themeID, params.Route, displayName, body, now).Scan(
		&p.ID, &p.ThemeID, &p.Route, &p.Name, &p.MdxBody, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to upsert theme page")
	}
	s.publishThemePageUpdated(ctx, themeID, params.Route, p.MdxBody)
	return &p, nil
}

type UpdateThemePageParams struct {
	Route   string `json:"route"`
	Name    string `json:"name,omitempty"`
	MdxBody string `json:"mdx_body"`
}

// AddThemeComponent adds a component to a theme.
//
//encore:api auth method=POST path=/themes/:name/components
func (s *Service) AddThemeComponent(ctx context.Context, name string, params *AddThemeComponentParams) (*ThemeComponent, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	themeID, err := s.themeIDByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if params == nil || params.ComponentKey == "" || params.MdxBody == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "component_key and mdx_body required"}
	}
	now := time.Now()
	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_components (id, theme_id, component_key, mdx_body, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $4)
	`, themeID, params.ComponentKey, params.MdxBody, now)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to add theme component")
	}
	var c ThemeComponent
	err = s.db.QueryRow(ctx, `SELECT id, theme_id, component_key, mdx_body, created_at, updated_at FROM theme_components WHERE theme_id = $1 AND component_key = $2`, themeID, params.ComponentKey).Scan(&c.ID, &c.ThemeID, &c.ComponentKey, &c.MdxBody, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to get added component")
	}
	s.publishThemeComponentUpdated(ctx, themeID, params.ComponentKey, c.MdxBody)
	return &c, nil
}

type AddThemeComponentParams struct {
	ComponentKey string `json:"component_key"`
	MdxBody      string `json:"mdx_body"`
}

// UpdateThemeComponent updates a theme component by key (key in body).
//
//encore:api auth method=PUT path=/themes/:name/components
func (s *Service) UpdateThemeComponent(ctx context.Context, name string, params *UpdateThemeComponentParams) (*ThemeComponent, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	themeID, err := s.themeIDByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if params == nil || params.ComponentKey == "" || params.MdxBody == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "component_key and mdx_body required"}
	}
	now := time.Now()
	res, err := s.db.Exec(ctx, `UPDATE theme_components SET mdx_body = $3, updated_at = $4 WHERE theme_id = $1 AND component_key = $2`, themeID, params.ComponentKey, params.MdxBody, now)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update theme component")
	}
	if res.RowsAffected() == 0 {
		return nil, &errs.Error{Code: errs.NotFound, Message: "theme component not found"}
	}
	var c ThemeComponent
	err = s.db.QueryRow(ctx, `SELECT id, theme_id, component_key, mdx_body, created_at, updated_at FROM theme_components WHERE theme_id = $1 AND component_key = $2`, themeID, params.ComponentKey).Scan(&c.ID, &c.ThemeID, &c.ComponentKey, &c.MdxBody, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to get component")
	}
	s.publishThemeComponentUpdated(ctx, themeID, params.ComponentKey, c.MdxBody)
	return &c, nil
}

type UpdateThemeComponentParams struct {
	ComponentKey string `json:"component_key"`
	MdxBody      string `json:"mdx_body"`
}

func (s *Service) themeIDByName(ctx context.Context, name string) (string, error) {
	var id string
	err := s.db.QueryRow(ctx, `SELECT id FROM themes WHERE name = $1`, name).Scan(&id)
	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return "", &errs.Error{Code: errs.NotFound, Message: "theme not found"}
		}
		return "", errs.WrapCode(err, errs.Internal, "failed to get theme")
	}
	return id, nil
}

func (s *Service) publishThemePageUpdated(ctx context.Context, themeID, route, snippet string) {
	rows, err := s.db.Query(ctx, `SELECT id FROM shops WHERE theme_id = $1`, themeID)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var shopID string
		if err := rows.Scan(&shopID); err != nil {
			return
		}
		_, _ = events.ThemePageUpdatedTopic.Publish(ctx, &events.ThemePageUpdated{
			ShopID:  shopID,
			ThemeID: themeID,
			Route:   route,
			Snippet: snippet,
		})
	}
}

func (s *Service) publishThemeComponentUpdated(ctx context.Context, themeID, componentKey, snippet string) {
	rows, err := s.db.Query(ctx, `SELECT id FROM shops WHERE theme_id = $1`, themeID)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var shopID string
		if err := rows.Scan(&shopID); err != nil {
			return
		}
		_, _ = events.ThemeComponentUpdatedTopic.Publish(ctx, &events.ThemeComponentUpdated{
			ShopID:       shopID,
			ThemeID:      themeID,
			ComponentKey: componentKey,
			Snippet:      snippet,
		})
	}
}

// GetShopIDsByThemeIDParams is the input for GetShopIDsByThemeID.
type GetShopIDsByThemeIDParams struct {
	ThemeID string `json:"theme_id"`
}

// GetShopIDsByThemeID returns shop IDs that use the given theme (for RAG indexing from ai service).
//
//encore:api private
func (s *Service) GetShopIDsByThemeID(ctx context.Context, params *GetShopIDsByThemeIDParams) (*ShopIDsResponse, error) {
	if params == nil || params.ThemeID == "" {
		return &ShopIDsResponse{ShopIDs: nil}, nil
	}
	rows, err := s.db.Query(ctx, `SELECT id FROM shops WHERE theme_id = $1`, params.ThemeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list shops")
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan")
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list shops")
	}
	return &ShopIDsResponse{ShopIDs: ids}, nil
}

// ShopIDsResponse is the response from GetShopIDsByThemeID.
type ShopIDsResponse struct {
	ShopIDs []string `json:"shop_ids"`
}

func (s *Service) getThemeByID(ctx context.Context, id string) (*ThemeRecord, error) {
	var t ThemeRecord
	err := s.db.QueryRow(ctx, `
		SELECT id, name, primary_color, background_color, accent_color, text_color, text_muted_color, font_heading, font_body, header_style, border_radius, created_at, updated_at
		FROM themes WHERE id = $1
	`, id).Scan(&t.ID, &t.Name, &t.PrimaryColor, &t.BackgroundColor, &t.AccentColor, &t.TextColor, &t.TextMutedColor, &t.FontHeading, &t.FontBody, &t.HeaderStyle, &t.BorderRadius, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to get theme")
	}
	return &t, nil
}

// isThemeToolName returns true if name looks like an AI tool name (e.g. get_theme_page),
// so we do not persist it as a page display name.
func isThemeToolName(name string) bool {
	switch strings.TrimSpace(name) {
	case "get_theme_page", "update_theme_page", "get_theme_component", "update_theme_component":
		return true
	}
	return false
}

// pageDisplayNameFromRoute returns a human-readable display name from a route (e.g. "/" -> "Home", "/products" -> "Products").
func pageDisplayNameFromRoute(route string) string {
	route = strings.TrimSpace(route)
	if route == "" || route == "/" {
		return "Home"
	}
	path := strings.Trim(route, "/")
	if path == "" {
		return "Home"
	}
	// Take last segment for nested routes (e.g. /product/123 -> product)
	if idx := strings.LastIndex(path, "/"); idx >= 0 {
		path = path[idx+1:]
	}
	path = strings.ReplaceAll(path, "-", " ")
	if path == "" {
		return route
	}
	return strings.ToUpper(path[:1]) + path[1:]
}

func (s *Service) listThemePages(ctx context.Context, themeID string) ([]ThemePage, error) {
	rows, err := s.db.Query(ctx, `SELECT id, theme_id, route, name, mdx_body, created_at, updated_at FROM theme_pages WHERE theme_id = $1 ORDER BY route`, themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list theme pages")
	}
	defer rows.Close()
	var list []ThemePage
	for rows.Next() {
		var p ThemePage
		if err := rows.Scan(&p.ID, &p.ThemeID, &p.Route, &p.Name, &p.MdxBody, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan page")
		}
		list = append(list, p)
	}
	return list, nil
}

func (s *Service) listThemeComponents(ctx context.Context, themeID string) ([]ThemeComponent, error) {
	rows, err := s.db.Query(ctx, `SELECT id, theme_id, component_key, mdx_body, created_at, updated_at FROM theme_components WHERE theme_id = $1 ORDER BY component_key`, themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list theme components")
	}
	defer rows.Close()
	var list []ThemeComponent
	for rows.Next() {
		var c ThemeComponent
		if err := rows.Scan(&c.ID, &c.ThemeID, &c.ComponentKey, &c.MdxBody, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan component")
		}
		list = append(list, c)
	}
	return list, nil
}
