-- Migration: Add layouts, schema, blocks, and route matching support
-- Following Shopify Online Store 2.0 architecture

-- 1. Add schema column to theme_components for UI editor configuration
-- This enables defining what props are configurable and their types
ALTER TABLE theme_components ADD COLUMN schema JSONB NOT NULL DEFAULT '{"settings":[]}';

COMMENT ON COLUMN theme_components.schema IS 'UI schema for theme editor - defines configurable settings with types, labels, defaults';

-- 2. Add route matching and data source fields to theme_pages
-- Enables dynamic pages like /products/:slug and /collections/:handle
ALTER TABLE theme_pages ADD COLUMN route_pattern VARCHAR(500);
ALTER TABLE theme_pages ADD COLUMN data_source VARCHAR(100);

COMMENT ON COLUMN theme_pages.route_pattern IS 'URL pattern for matching, e.g. /products/:slug, /collections/:handle';
COMMENT ON COLUMN theme_pages.data_source IS 'Data source type: product, collection, blog_post, custom';

-- 3. Create theme_layouts table for section groups (header/footer)
-- Shopify equivalent: header-group.json, footer-group.json
CREATE TABLE theme_layouts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT false,
    header_components JSONB NOT NULL DEFAULT '[]',
    footer_components JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(theme_id, name)
);

COMMENT ON TABLE theme_layouts IS 'Reusable page layouts with header/footer component groups';

-- 4. Add layout_id reference to theme_pages
ALTER TABLE theme_pages ADD COLUMN layout_id UUID REFERENCES theme_layouts(id) ON DELETE SET NULL;

-- 5. Create component_blocks table for nested elements within sections
-- Enables blocks like individual buttons, headings, images within a hero section
CREATE TABLE component_blocks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    page_component_id UUID NOT NULL REFERENCES page_components(id) ON DELETE CASCADE,
    block_type VARCHAR(100) NOT NULL,
    settings JSONB NOT NULL DEFAULT '{}',
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE component_blocks IS 'Nested blocks within page components';

-- 6. Create indexes for performance
CREATE INDEX idx_theme_layouts_theme_id ON theme_layouts(theme_id);
CREATE INDEX idx_theme_layouts_default ON theme_layouts(theme_id, is_default) WHERE is_default = true;
CREATE INDEX idx_theme_pages_layout_id ON theme_pages(layout_id);
CREATE INDEX idx_theme_pages_route_pattern ON theme_pages(route_pattern);
CREATE INDEX idx_theme_pages_data_source ON theme_pages(data_source);
CREATE INDEX idx_component_blocks_page_component ON component_blocks(page_component_id);
CREATE INDEX idx_component_blocks_sort ON component_blocks(page_component_id, sort_order);
