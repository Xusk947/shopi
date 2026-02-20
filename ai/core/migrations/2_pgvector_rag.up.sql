-- RAG: pgvector + theme/product/rule chunks (768-d, Nomic from rust-embed-service).
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE theme_chunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id TEXT NOT NULL,
    theme_id TEXT NOT NULL,
    source_type TEXT NOT NULL CHECK (source_type IN ('page', 'component')),
    source_id TEXT NOT NULL,
    route_or_key TEXT NOT NULL,
    snippet TEXT NOT NULL,
    embedding vector(768) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(shop_id, source_type, source_id)
);
CREATE INDEX idx_theme_chunks_shop ON theme_chunks(shop_id);
CREATE INDEX idx_theme_chunks_embedding ON theme_chunks USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);

CREATE TABLE product_chunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    snippet TEXT NOT NULL,
    embedding vector(768) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(shop_id, product_id)
);
CREATE INDEX idx_product_chunks_shop ON product_chunks(shop_id);
CREATE INDEX idx_product_chunks_embedding ON product_chunks USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);

CREATE TABLE rule_chunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source TEXT NOT NULL,
    section_title TEXT NOT NULL,
    snippet TEXT NOT NULL,
    embedding vector(768) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(source, section_title)
);
CREATE INDEX idx_rule_chunks_embedding ON rule_chunks USING ivfflat (embedding vector_cosine_ops) WITH (lists = 50);

-- Generic knowledge chunks (text or image) for RAG.
CREATE TABLE knowledge_chunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id TEXT,
    kind TEXT NOT NULL CHECK (kind IN ('text', 'image')),
    source_ref TEXT,
    snippet TEXT,
    embedding vector(768) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_knowledge_chunks_shop ON knowledge_chunks(shop_id);
CREATE INDEX idx_knowledge_chunks_embedding ON knowledge_chunks USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
