package shops

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"gopkg.in/yaml.v3"
)

// toStrMap recursively converts map[interface{}]interface{} (from YAML) to map[string]interface{}.
func toStrMap(m map[interface{}]interface{}) map[string]interface{} {
	out := make(map[string]interface{})
	for k, v := range m {
		sk, ok := k.(string)
		if !ok {
			continue
		}
		if nested, ok := v.(map[interface{}]interface{}); ok {
			out[sk] = toStrMap(nested)
		} else {
			out[sk] = v
		}
	}
	return out
}

// flattenYaml turns a nested map (from YAML) into flat dot-separated keys.
func flattenYaml(m map[string]interface{}, prefix string) map[string]string {
	out := make(map[string]string)
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		switch val := v.(type) {
		case map[string]interface{}:
			for k2, v2 := range flattenYaml(val, key) {
				out[k2] = v2
			}
		case map[interface{}]interface{}:
			for k2, v2 := range flattenYaml(toStrMap(val), key) {
				out[k2] = v2
			}
		case string:
			out[key] = val
		default:
			if v != nil {
				out[key] = stringVal(v)
			}
		}
	}
	return out
}

func stringVal(v interface{}) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return ""
	}
}

// importThemeTranslationsFromDisk reads locales from themeDir/locales/*.yaml and inserts into theme_translations.
func (s *Service) importThemeTranslationsFromDisk(ctx context.Context, themeID, themeDir string) error {
	localesDir := filepath.Join(themeDir, "locales")
	entries, err := os.ReadDir(localesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return errs.WrapCode(err, errs.Internal, "failed to read theme locales dir")
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") && !strings.HasSuffix(e.Name(), ".yml") {
			continue
		}
		locale := strings.TrimSuffix(e.Name(), ".yaml")
		locale = strings.TrimSuffix(locale, ".yml")
		fullPath := filepath.Join(localesDir, e.Name())
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return errs.WrapCode(err, errs.Internal, "failed to read locale file")
		}
		var raw map[string]interface{}
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return errs.WrapCode(err, errs.Internal, "failed to parse locale YAML")
		}
		flat := flattenYaml(raw, "")
		for key, value := range flat {
			_, err = s.db.Exec(ctx, `
				INSERT INTO theme_translations (theme_id, locale, key, value, created_at, updated_at)
				VALUES ($1, $2, $3, $4, NOW(), NOW())
				ON CONFLICT (theme_id, locale, key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
			`, themeID, locale, key, value)
			if err != nil {
				return errs.WrapCode(err, errs.Internal, "failed to upsert translation")
			}
		}
	}
	return nil
}

// GetShopTranslationsResponse is the response for GetShopTranslations (key-value map for storefront).
type GetShopTranslationsResponse struct {
	Translations map[string]string `json:"translations"`
}

// GetShopTranslations returns all translations for the shop's active theme and locale (public, for storefront).
//
//encore:api public method=GET path=/shops/:shopID/translations/:locale
func (s *Service) GetShopTranslations(ctx context.Context, shopID string, locale string) (*GetShopTranslationsResponse, error) {
	themeName, err := s.activeThemeNameForShop(ctx, shopID)
	if err != nil {
		return nil, err
	}
	themeID, err := s.themeIDByName(ctx, themeName)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT key, value FROM theme_translations WHERE theme_id = $1 AND locale = $2`, themeID, locale)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list translations")
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan translation")
		}
		out[k] = v
	}
	return &GetShopTranslationsResponse{Translations: out}, nil
}

// ThemeTranslationItem is one key-value for the dashboard.
type ThemeTranslationItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ListThemeTranslationsResponse is the list of translations for a theme+locale.
type ListThemeTranslationsResponse struct {
	Items []ThemeTranslationItem `json:"items"`
}

// ListThemeTranslations returns translations for a theme and locale (auth, for dashboard).
//
//encore:api auth method=GET path=/themes/:name/translations/:locale
func (s *Service) ListThemeTranslations(ctx context.Context, name string, locale string) (*ListThemeTranslationsResponse, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	themeID, err := s.themeIDByName(ctx, name)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT key, value FROM theme_translations WHERE theme_id = $1 AND locale = $2 ORDER BY key`, themeID, locale)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list translations")
	}
	defer rows.Close()
	var items []ThemeTranslationItem
	for rows.Next() {
		var item ThemeTranslationItem
		if err := rows.Scan(&item.Key, &item.Value); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan translation")
		}
		items = append(items, item)
	}
	return &ListThemeTranslationsResponse{Items: items}, nil
}

// UpsertThemeTranslationParams is the body for upserting one translation.
type UpsertThemeTranslationParams struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// UpsertThemeTranslation creates or updates one translation (auth).
//
//encore:api auth method=PUT path=/themes/:name/translations/:locale
func (s *Service) UpsertThemeTranslation(ctx context.Context, name string, locale string, params *UpsertThemeTranslationParams) (*ThemeTranslationItem, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	if params == nil || params.Key == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "key required"}
	}
	themeID, err := s.themeIDByName(ctx, name)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_translations (theme_id, locale, key, value, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (theme_id, locale, key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, themeID, locale, params.Key, params.Value)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to upsert translation")
	}
	return &ThemeTranslationItem{Key: params.Key, Value: params.Value}, nil
}
