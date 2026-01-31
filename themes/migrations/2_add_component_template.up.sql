-- Add template column to theme_components
ALTER TABLE theme_components ADD COLUMN template JSONB NOT NULL DEFAULT '{}';
