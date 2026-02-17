-- Named themes (e.g. "nike"): visual settings + MDX content in theme_pages / theme_components.
CREATE TABLE themes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    primary_color TEXT NOT NULL DEFAULT '#111111',
    background_color TEXT NOT NULL DEFAULT '#ffffff',
    accent_color TEXT NOT NULL DEFAULT '#757575',
    text_color TEXT NOT NULL DEFAULT '#111111',
    text_muted_color TEXT NOT NULL DEFAULT '#757575',
    font_heading TEXT NOT NULL DEFAULT 'Helvetica Neue, Arial, sans-serif',
    font_body TEXT NOT NULL DEFAULT 'Helvetica Neue, Arial, sans-serif',
    header_style TEXT NOT NULL DEFAULT 'nike',
    border_radius TEXT NOT NULL DEFAULT '0',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE theme_pages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    route TEXT NOT NULL,
    name TEXT,
    mdx_body TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(theme_id, route)
);

CREATE TABLE theme_components (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    component_key TEXT NOT NULL,
    mdx_body TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(theme_id, component_key)
);

ALTER TABLE shops ADD COLUMN theme_id UUID REFERENCES themes(id) ON DELETE SET NULL;
CREATE INDEX idx_themes_name ON themes(name);
CREATE INDEX idx_theme_pages_theme_id ON theme_pages(theme_id);
CREATE INDEX idx_theme_components_theme_id ON theme_components(theme_id);
CREATE INDEX idx_shops_theme_id ON shops(theme_id);
