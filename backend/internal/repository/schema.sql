DROP TABLE IF EXISTS chunks;
DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS ingest_runs;
DROP TABLE IF EXISTS ingest_state;

CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE chunks (
    id         bigserial PRIMARY KEY,
    source     text NOT NULL,
    source_url text NOT NULL DEFAULT '',
    content    text NOT NULL,
    embedding  vector(768) NOT NULL
);

CREATE INDEX chunks_embedding_idx ON chunks USING hnsw (embedding vector_cosine_ops);

CREATE TABLE ingest_state (
    id          boolean PRIMARY KEY DEFAULT TRUE CHECK (id),
    provider    text NOT NULL,
    embed_model text NOT NULL
);
