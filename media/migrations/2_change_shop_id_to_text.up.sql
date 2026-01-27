-- Change shop_id from UUID to TEXT in all media tables

-- 1. shop_storage_settings
ALTER TABLE shop_storage_settings ALTER COLUMN shop_id TYPE TEXT USING shop_id::TEXT;

-- 2. media_files
ALTER TABLE media_files ALTER COLUMN shop_id TYPE TEXT USING shop_id::TEXT;

-- 3. upload_sessions
ALTER TABLE upload_sessions ALTER COLUMN shop_id TYPE TEXT USING shop_id::TEXT;
