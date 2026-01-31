-- Create theme_pages table for storing page routes and layouts
CREATE TABLE theme_pages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    route VARCHAR(500) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    meta_data JSONB NOT NULL DEFAULT '{}',
    is_dynamic BOOLEAN NOT NULL DEFAULT false,
    layout_config JSONB NOT NULL DEFAULT '{}',
    seo_config JSONB NOT NULL DEFAULT '{}',
    is_active BOOLEAN NOT NULL DEFAULT true,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(theme_id, route)
);

-- Create page_components junction table for linking components to pages
CREATE TABLE page_components (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    page_id UUID NOT NULL REFERENCES theme_pages(id) ON DELETE CASCADE,
    component_id UUID NOT NULL REFERENCES theme_components(id) ON DELETE CASCADE,
    section VARCHAR(100) NOT NULL DEFAULT 'main',
    sort_order INTEGER NOT NULL DEFAULT 0,
    props JSONB NOT NULL DEFAULT '{}',
    conditions JSONB NOT NULL DEFAULT '{}',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for better query performance
CREATE INDEX idx_theme_pages_theme_id ON theme_pages(theme_id);
CREATE INDEX idx_theme_pages_route ON theme_pages(route);
CREATE INDEX idx_theme_pages_active ON theme_pages(theme_id, is_active);
CREATE INDEX idx_page_components_page_id ON page_components(page_id);
CREATE INDEX idx_page_components_component_id ON page_components(component_id);
CREATE INDEX idx_page_components_section ON page_components(page_id, section, sort_order);
