-- Shop storage settings and limits
CREATE TABLE shop_storage_settings (
    shop_id UUID PRIMARY KEY,
    max_file_size_bytes BIGINT NOT NULL DEFAULT 20971520,      -- 20MB default
    max_storage_bytes BIGINT NOT NULL DEFAULT 2147483648,      -- 2GB default
    used_storage_bytes BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Media files (originals)
CREATE TABLE media_files (
    id UUID PRIMARY KEY,
    shop_id UUID NOT NULL,
    original_filename TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    file_size_bytes BIGINT NOT NULL,
    width INTEGER,
    height INTEGER,
    storage_key TEXT NOT NULL,           -- S3 key for original file
    webp_storage_key TEXT,               -- S3 key for converted webp
    alt_text TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_media_files_shop_id ON media_files(shop_id);
CREATE INDEX idx_media_files_storage_key ON media_files(storage_key);

-- Cached transformed versions (CDN cache)
CREATE TABLE media_cache (
    id UUID PRIMARY KEY,
    media_id UUID NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    transform_params TEXT NOT NULL,       -- e.g., "w=200&h=200&fit=cover"
    storage_key TEXT NOT NULL,            -- S3 key for cached version
    file_size_bytes BIGINT NOT NULL,
    width INTEGER,
    height INTEGER,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_media_cache_media_id ON media_cache(media_id);
CREATE INDEX idx_media_cache_transform ON media_cache(media_id, transform_params);

-- Upload sessions for presigned URLs
CREATE TABLE upload_sessions (
    id UUID PRIMARY KEY,
    shop_id UUID NOT NULL,
    presigned_url TEXT NOT NULL,
    storage_key TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    completed BOOLEAN NOT NULL DEFAULT false,
    media_id UUID REFERENCES media_files(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_upload_sessions_shop_id ON upload_sessions(shop_id);
CREATE INDEX idx_upload_sessions_expires ON upload_sessions(expires_at);
