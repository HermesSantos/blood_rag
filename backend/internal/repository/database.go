package repository

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

//go:embed schema.sql
var schemaSQL string

type Database struct {
	pool *pgxpool.Pool
}

func Connect(ctx context.Context, databaseURL string) (*Database, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		if _, err := conn.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS vector"); err != nil {
			return err
		}
		return pgxvec.RegisterTypes(ctx, conn)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Database{pool: pool}, nil
}

func (d *Database) Close() {
	d.pool.Close()
}

func (d *Database) Migrate(ctx context.Context) error {
	var exists bool
	err := d.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = 'chunks'
		)
	`).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		var hasSource bool
		if err := d.pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'chunks' AND column_name = 'source'
			)
		`).Scan(&hasSource); err != nil {
			return err
		}
		if hasSource {
			return d.ensureIngestState(ctx)
		}
	}
	if _, err = d.pool.Exec(ctx, schemaSQL); err != nil {
		return err
	}
	return d.ensureIngestState(ctx)
}

func (d *Database) ensureIngestState(ctx context.Context) error {
	_, err := d.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS ingest_state (
			id          boolean PRIMARY KEY DEFAULT TRUE CHECK (id),
			provider    text NOT NULL,
			embed_model text NOT NULL
		)
	`)
	return err
}

func (d *Database) Chunks() *ChunkRepository {
	return NewChunkRepository(d.pool)
}
