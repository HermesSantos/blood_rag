package llm

import (
	"context"
	"fmt"
	"strings"

	"rag-blood/backend/internal/cohere"
	"rag-blood/backend/internal/config"
	"rag-blood/backend/internal/gemini"
	"rag-blood/backend/internal/model"
)

type Client interface {
	Name() string
	EmbedModel() string
	EmbedBatchSize() int
	EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error)
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
	Rerank(ctx context.Context, query string, documents []string, topN int) ([]model.Rank, error)
	Stream(ctx context.Context, prompt string, onToken func(string) error) error
}

func New(ctx context.Context, cfg config.Config) (Client, error) {
	switch cfg.Provider {
	case config.ProviderGemini:
		if cfg.GeminiAPIKey == "" {
			return nil, nil
		}
		return gemini.New(ctx, cfg.GeminiAPIKey)
	case config.ProviderCohere:
		if cfg.CohereAPIKey == "" {
			return nil, nil
		}
		return cohere.New(cfg.CohereAPIKey), nil
	default:
		return nil, fmt.Errorf("LLM_PROVIDER inválido: %s (use gemini ou cohere)", cfg.Provider)
	}
}

func MissingKeyMessage(provider string) string {
	switch strings.ToLower(provider) {
	case config.ProviderCohere:
		return "COHERE_API_KEY is required"
	default:
		return "GEMINI_API_KEY is required"
	}
}
