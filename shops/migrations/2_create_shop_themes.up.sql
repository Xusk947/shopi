-- Theme for storefront (Nike-style: dark header, light content, minimal).
-- One row per shop; frontend uses these as CSS variables.
CREATE TABLE shop_themes (
    shop_id UUID PRIMARY KEY REFERENCES shops(id) ON DELETE CASCADE,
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

CREATE INDEX idx_shop_themes_shop_id ON shop_themes(shop_id);
