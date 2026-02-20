-- Chat embeddings: vectors for text and images, scoped by user and shop.
-- pgvector for similarity search; dimension 768 (Nomic).
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE chat_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id TEXT NOT NULL,
    shop_id TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('text', 'image')),
    text_content TEXT,
    media_id UUID,
    embedding vector(768) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_chat_embeddings_user_shop ON chat_embeddings(user_id, shop_id);
CREATE INDEX idx_chat_embeddings_shop ON chat_embeddings(shop_id);
CREATE INDEX idx_chat_embeddings_created ON chat_embeddings(created_at DESC);
