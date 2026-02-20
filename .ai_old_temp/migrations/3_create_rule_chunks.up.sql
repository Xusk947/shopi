-- Rule/skill chunks for RAG (global, no shop_id). Vector(768), Nomic.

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
