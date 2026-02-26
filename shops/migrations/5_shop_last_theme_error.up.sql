-- Store last theme render/compile error so the design AI can see and fix it.
ALTER TABLE shops ADD COLUMN IF NOT EXISTS last_theme_error TEXT;
