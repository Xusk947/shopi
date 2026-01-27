-- Create themes table
CREATE TABLE themes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    version VARCHAR(50) NOT NULL DEFAULT '1.0.0',
    is_published BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create theme_globals table for storing global styles (colors, fonts, spacing, etc.)
CREATE TABLE theme_globals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    colors JSONB NOT NULL DEFAULT '{}',
    typography JSONB NOT NULL DEFAULT '{}',
    spacing JSONB NOT NULL DEFAULT '{}',
    borders JSONB NOT NULL DEFAULT '{}',
    shadows JSONB NOT NULL DEFAULT '{}',
    other_styles JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(theme_id)
);

-- Create theme_components table for storing shadcn component configurations
CREATE TABLE theme_components (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    component_name VARCHAR(255) NOT NULL,
    component_type VARCHAR(100) NOT NULL,
    config JSONB NOT NULL DEFAULT '{}',
    styles JSONB NOT NULL DEFAULT '{}',
    variants JSONB NOT NULL DEFAULT '{}',
    default_props JSONB NOT NULL DEFAULT '{}',
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(theme_id, component_name)
);

-- Create shop_themes table to link themes to shops
CREATE TABLE shop_themes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id UUID NOT NULL,
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    is_active BOOLEAN NOT NULL DEFAULT false,
    activated_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(shop_id, theme_id)
);

-- Create theme_versions table for version history
CREATE TABLE theme_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    theme_id UUID NOT NULL REFERENCES themes(id) ON DELETE CASCADE,
    version VARCHAR(50) NOT NULL,
    snapshot JSONB NOT NULL,
    created_by VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(theme_id, version)
);

-- Create indexes for better query performance
CREATE INDEX idx_themes_published ON themes(is_published);
CREATE INDEX idx_theme_components_theme_id ON theme_components(theme_id);
CREATE INDEX idx_theme_components_type ON theme_components(component_type);
CREATE INDEX idx_shop_themes_shop_id ON shop_themes(shop_id);
CREATE INDEX idx_shop_themes_active ON shop_themes(shop_id, is_active);
CREATE INDEX idx_theme_versions_theme_id ON theme_versions(theme_id);
