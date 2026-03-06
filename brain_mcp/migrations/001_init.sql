-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Memories table with vector embeddings
CREATE TABLE IF NOT EXISTS memories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content     TEXT NOT NULL,
    summary     TEXT,
    tags        TEXT[],
    embedding   vector(768),   -- nomic-embed-text (Ollama default)
    metadata    JSONB DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for vector similarity search (cosine distance)
CREATE INDEX IF NOT EXISTS memories_embedding_idx
    ON memories USING hnsw (embedding vector_cosine_ops);

-- Index for tag filtering
CREATE INDEX IF NOT EXISTS memories_tags_idx ON memories USING GIN (tags);

-- Index for metadata filtering
CREATE INDEX IF NOT EXISTS memories_metadata_idx ON memories USING GIN (metadata);

-- Auto-update updated_at
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER memories_updated_at
    BEFORE UPDATE ON memories
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
