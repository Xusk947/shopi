-- Products table (main product entity)
-- Status: draft, active, archived
CREATE TYPE product_status AS ENUM ('draft', 'active', 'archived');

CREATE TABLE products (
    id UUID PRIMARY KEY,
    shop_id UUID NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    slug TEXT NOT NULL,
    status product_status NOT NULL DEFAULT 'draft',
    vendor TEXT,
    product_type TEXT,
    tags TEXT[],
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    published_at TIMESTAMP,
    UNIQUE(shop_id, slug)
);

CREATE INDEX idx_products_shop_id ON products(shop_id);
CREATE INDEX idx_products_status ON products(status);
CREATE INDEX idx_products_slug ON products(slug);

-- Product Options (e.g., Size, Color)
CREATE TABLE product_options (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(product_id, name)
);

CREATE INDEX idx_product_options_product_id ON product_options(product_id);

-- Product Option Values (e.g., Small, Medium, Large for Size option)
CREATE TABLE product_option_values (
    id UUID PRIMARY KEY,
    option_id UUID NOT NULL REFERENCES product_options(id) ON DELETE CASCADE,
    value TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(option_id, value)
);

CREATE INDEX idx_product_option_values_option_id ON product_option_values(option_id);

-- Product Variants (specific purchasable combinations)
-- Each variant represents a unique combination of option values
CREATE TABLE product_variants (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    sku TEXT,
    barcode TEXT,
    price DECIMAL(10, 2),
    compare_at_price DECIMAL(10, 2),
    cost_per_item DECIMAL(10, 2),
    inventory_quantity INTEGER NOT NULL DEFAULT 0,
    weight DECIMAL(10, 3),
    weight_unit TEXT DEFAULT 'kg',
    requires_shipping BOOLEAN NOT NULL DEFAULT true,
    is_taxable BOOLEAN NOT NULL DEFAULT true,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_product_variants_product_id ON product_variants(product_id);
CREATE INDEX idx_product_variants_sku ON product_variants(sku);

-- Links variants to their option values
-- A variant can have multiple option values (e.g., Size: M + Color: Red)
CREATE TABLE variant_option_values (
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    option_value_id UUID NOT NULL REFERENCES product_option_values(id) ON DELETE CASCADE,
    PRIMARY KEY (variant_id, option_value_id)
);

CREATE INDEX idx_variant_option_values_variant_id ON variant_option_values(variant_id);
CREATE INDEX idx_variant_option_values_option_value_id ON variant_option_values(option_value_id);

-- Product Media References (links to media service)
CREATE TABLE product_media (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    media_id UUID NOT NULL,  -- Reference to media service file
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_product_media_product_id ON product_media(product_id);
CREATE INDEX idx_product_media_media_id ON product_media(media_id);

-- Variant Media References
CREATE TABLE variant_media (
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    media_id UUID NOT NULL,  -- Reference to media service file
    position INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (variant_id, media_id)
);

CREATE INDEX idx_variant_media_media_id ON variant_media(media_id);

-- Option Value Media References (e.g., swatches or specific images for a color)
CREATE TABLE option_value_media (
    option_value_id UUID NOT NULL REFERENCES product_option_values(id) ON DELETE CASCADE,
    media_id UUID NOT NULL,  -- Reference to media service file
    position INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (option_value_id, media_id)
);

CREATE INDEX idx_option_value_media_option_value_id ON option_value_media(option_value_id);
CREATE INDEX idx_option_value_media_media_id ON option_value_media(media_id);
