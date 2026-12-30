package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	"rag-blood/backend/internal/llm"
	"rag-blood/backend/internal/model"
	"rag-blood/backend/internal/repository"
)

const (
	searchLimit    = 8
	candidateLimit = 24
)

type ChatService struct {
	llm    llm.Client
	chunks *repository.ChunkRepository
}

func NewChatService(client llm.Client, chunks *repository.ChunkRepository) *ChatService {
	return &ChatService{llm: client, chunks: chunks}
}

func (s *ChatService) Ask(
	ctx context.Context,
	question string,
	history []model.Turn,
	onSources func([]model.Hit) error,
	onToken func(string) error,
) error {
	vec, err := s.llm.EmbedQuery(ctx, question)
	if err != nil {
		return err
	}
	hits, err := s.chunks.Search(ctx, vec, candidateLimit)
	if err != nil {
		return err
	}
	hits = s.rerank(ctx, question, hits)
	if err := onSources(hits); err != nil {
		return err
	}
	return s.llm.Stream(ctx, prompt(question, history, hits), onToken)
}

func (s *ChatService) rerank(ctx context.Context, question string, hits []model.Hit) []model.Hit {
	if len(hits) == 0 {
		return hits
	}
	docs := make([]string, len(hits))
	for i, hit := range hits {
		docs[i] = hit.SourcePath + "\n" + hit.Content
	}
	topN := searchLimit
	if topN > len(hits) {
		topN = len(hits)
	}
	ranks, err := s.llm.Rerank(ctx, question, docs, topN)
	if err != nil {
		log.Printf("rerank: %v", err)
		if len(hits) > searchLimit {
			return hits[:searchLimit]
		}
		return hits
	}
	return applyRanks(hits, ranks)
}

func applyRanks(hits []model.Hit, ranks []model.Rank) []model.Hit {
	out := make([]model.Hit, 0, len(ranks))
	seen := make(map[int]bool, len(ranks))
	for _, rank := range ranks {
		if rank.Index < 0 || rank.Index >= len(hits) || seen[rank.Index] {
			continue
		}
		seen[rank.Index] = true
		hit := hits[rank.Index]
		hit.Score = rank.Score
		out = append(out, hit)
	}
	if len(out) == 0 {
		if len(hits) > searchLimit {
			return hits[:searchLimit]
		}
		return hits
	}
	return out
}

func prompt(question string, history []model.Turn, hits []model.Hit) string {
	var b strings.Builder
	b.WriteString("Responda só com base nestes trechos da documentação da linguagem Blood. Se não estiver neles, diga que a documentação atual não cobre isso.\n\n")
	for i, hit := range hits {
		fmt.Fprintf(&b, "[%d] %s\n%s\n\n", i+1, hit.SourcePath, hit.Content)
	}
	for _, turn := range history {
		fmt.Fprintf(&b, "%s: %s\n", turn.Role, turn.Content)
	}
	b.WriteString("Pergunta: ")
	b.WriteString(question)
	return b.String()
}
