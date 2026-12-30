package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"

	"rag-blood/backend/internal/model"
)

type ChunkRepository struct {
	pool *pgxpool.Pool
}

func NewChunkRepository(pool *pgxpool.Pool) *ChunkRepository {
	return &ChunkRepository{pool: pool}
}

func (r *ChunkRepository) Count(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM chunks`).Scan(&n)
	return n, err
}

type IngestState struct {
	Provider   string
	EmbedModel string
}

func (r *ChunkRepository) IngestState(ctx context.Context) (IngestState, error) {
	var state IngestState
	err := r.pool.QueryRow(ctx, `
		SELECT provider, embed_model
		FROM ingest_state
		WHERE id = TRUE
	`).Scan(&state.Provider, &state.EmbedModel)
	if err != nil {
		return IngestState{}, err
	}
	return state, nil
}

func (r *ChunkRepository) SaveIngestState(ctx context.Context, provider, embedModel string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO ingest_state (id, provider, embed_model)
		VALUES (TRUE, $1, $2)
		ON CONFLICT (id) DO UPDATE
		SET provider = EXCLUDED.provider,
		    embed_model = EXCLUDED.embed_model
	`, provider, embedModel)
	return err
}

func (r *ChunkRepository) ReplaceAll(ctx context.Context, chunks []model.Chunk) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `TRUNCATE chunks RESTART IDENTITY`); err != nil {
		return err
	}
	for _, chunk := range chunks {
		if _, err := tx.Exec(ctx, `
			INSERT INTO chunks (source, source_url, content, embedding)
			VALUES ($1, $2, $3, $4)
		`, chunk.Source, chunk.SourceURL, chunk.Content, pgvector.NewVector(chunk.Embedding)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *ChunkRepository) Search(ctx context.Context, embedding []float32, limit int) ([]model.Hit, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, source, source_url, content, 1 - (embedding <=> $1) AS score
		FROM chunks
		ORDER BY embedding <=> $1
		LIMIT $2
	`, pgvector.NewVector(embedding), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hits := make([]model.Hit, 0, limit)
	for rows.Next() {
		var hit model.Hit
		if err := rows.Scan(&hit.ID, &hit.SourcePath, &hit.SourceURL, &hit.Content, &hit.Score); err != nil {
			return nil, err
		}
		hit.Title = hit.SourcePath
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}
