-- Switch from vector(1536) to vector(768) for local Ollama models (nomic-embed-text).
-- Upgrade index from ivfflat → hnsw (better recall, no training needed).
DROP INDEX IF EXISTS memories_embedding_idx;

ALTER TABLE memories
    ALTER COLUMN embedding TYPE vector(768)
    USING embedding::vector(768);

CREATE INDEX memories_embedding_idx
    ON memories USING hnsw (embedding vector_cosine_ops);
