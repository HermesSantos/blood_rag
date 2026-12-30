package service

import (
	"context"
	"fmt"
	"log"
	"sync"

	"rag-blood/backend/internal/docs"
	"rag-blood/backend/internal/llm"
	"rag-blood/backend/internal/model"
	"rag-blood/backend/internal/repository"
)

type IngestService struct {
	llm         llm.Client
	chunks      *repository.ChunkRepository
	githubToken string
	mu          sync.Mutex
}

func NewIngestService(client llm.Client, chunks *repository.ChunkRepository, githubToken string) *IngestService {
	return &IngestService{llm: client, chunks: chunks, githubToken: githubToken}
}

func (s *IngestService) Ingest(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	files, err := docs.Fetch(ctx, s.githubToken)
	if err != nil {
		return err
	}

	chunks := make([]model.Chunk, 0)
	for _, file := range files {
		for _, part := range docs.Split(file.Content) {
			chunks = append(chunks, model.Chunk{
				Source:    file.Path,
				SourceURL: file.URL,
				Content:   part,
			})
		}
		log.Printf("split %s", file.Path)
	}

	batchSize := s.llm.EmbedBatchSize()
	if batchSize < 1 {
		batchSize = 1
	}
	log.Printf("embedding %d chunks in batches of %d", len(chunks), batchSize)

	for start := 0; start < len(chunks); start += batchSize {
		end := start + batchSize
		if end > len(chunks) {
			end = len(chunks)
		}
		texts := make([]string, end-start)
		for i := start; i < end; i++ {
			texts[i-start] = chunks[i].Content
		}
		vecs, err := s.llm.EmbedDocuments(ctx, texts)
		if err != nil {
			return fmt.Errorf("batch %d-%d: %w", start, end, err)
		}
		if len(vecs) != len(texts) {
			return fmt.Errorf("batch %d-%d: esperava %d embeddings, veio %d", start, end, len(texts), len(vecs))
		}
		for i, vec := range vecs {
			chunks[start+i].Embedding = vec
		}
		log.Printf("embedded %d/%d", end, len(chunks))
	}

	if err := s.chunks.ReplaceAll(ctx, chunks); err != nil {
		return err
	}
	return s.chunks.SaveIngestState(ctx, s.llm.Name(), s.llm.EmbedModel())
}
