-- Theme translations: key-value per theme and locale. Filled on theme import from themes/<name>/locales/*.yaml.
CREATE TABLE theme_translations (
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    locale TEXT NOT NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    PRIMARY KEY (theme_id, locale, key)
);

CREATE INDEX idx_theme_translations_theme_locale ON theme_translations(theme_id, locale);
