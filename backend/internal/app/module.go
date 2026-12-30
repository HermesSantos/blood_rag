package app

import (
	"context"
	"errors"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"rag-blood/backend/internal/config"
	"rag-blood/backend/internal/controller"
	"rag-blood/backend/internal/llm"
	"rag-blood/backend/internal/repository"
	"rag-blood/backend/internal/routes"
	"rag-blood/backend/internal/service"
)

type Module struct {
	cfg    config.Config
	db     *repository.Database
	chunks *repository.ChunkRepository
	llm    llm.Client
	ingest *service.IngestService
	chat   *service.ChatService
	router *gin.Engine
}

func New(ctx context.Context, cfg config.Config) (*Module, error) {
	db, err := repository.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}

	chunks := db.Chunks()
	client, err := llm.New(ctx, cfg)
	if err != nil {
		db.Close()
		return nil, err
	}

	var (
		ingest *service.IngestService
		chat   *service.ChatService
	)
	missingKey := llm.MissingKeyMessage(cfg.Provider)
	if client != nil {
		log.Printf("llm provider: %s", client.Name())
		ingest = service.NewIngestService(client, chunks, cfg.GitHubToken)
		chat = service.NewChatService(client, chunks)
		if cfg.GitHubToken != "" {
			log.Print("github auth: enabled")
		} else {
			log.Print("github auth: disabled")
		}
	} else {
		log.Print(missingKey)
	}

	return &Module{
		cfg:    cfg,
		db:     db,
		chunks: chunks,
		llm:    client,
		ingest: ingest,
		chat:   chat,
		router: routes.Register(
			controller.NewChatController(chat, missingKey),
			controller.NewIngestController(ingest, missingKey),
		),
	}, nil
}

func (m *Module) Close() {
	m.db.Close()
}

func (m *Module) StartBackgroundJobs(ctx context.Context) {
	if m.ingest == nil {
		return
	}
	n, err := m.chunks.Count(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if n == 0 {
		m.reindex(ctx, "empty database")
		return
	}

	state, err := m.chunks.IngestState(ctx)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Fatal(err)
		}
		if m.llm.Name() == config.ProviderGemini {
			if err := m.chunks.SaveIngestState(ctx, m.llm.Name(), m.llm.EmbedModel()); err != nil {
				log.Fatal(err)
			}
			return
		}
		m.reindex(ctx, "missing ingest state")
		return
	}
	if state.Provider != m.llm.Name() || state.EmbedModel != m.llm.EmbedModel() {
		m.reindex(ctx, "provider or embed model changed")
	}
}

func (m *Module) reindex(ctx context.Context, reason string) {
	log.Printf("ingest: %s", reason)
	go func() {
		if err := m.ingest.Ingest(ctx); err != nil {
			log.Printf("ingest: %v", err)
		}
	}()
}

func (m *Module) Run() error {
	return m.router.Run(m.cfg.HTTPAddr)
}
