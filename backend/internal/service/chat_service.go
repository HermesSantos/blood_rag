package service

import (
	"context"
	"fmt"
	"strings"

	"rag-blood/backend/internal/llm"
	"rag-blood/backend/internal/model"
	"rag-blood/backend/internal/repository"
)

const searchLimit = 8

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
	hits, err := s.chunks.Search(ctx, vec, searchLimit)
	if err != nil {
		return err
	}
	if err := onSources(hits); err != nil {
		return err
	}
	return s.llm.Stream(ctx, prompt(question, history, hits), onToken)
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
