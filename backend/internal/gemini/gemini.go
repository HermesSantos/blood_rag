package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/genai"

	"rag-blood/backend/internal/model"
)

const (
	chatModel      = "gemini-3.6-flash"
	embedModel     = "gemini-embedding-2"
	embedDim       = int32(768)
	embedBatchSize = 100
)

type Client struct {
	inner *genai.Client
}

func New(ctx context.Context, apiKey string) (*Client, error) {
	inner, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, err
	}
	return &Client{inner: inner}, nil
}

func (c *Client) Name() string { return "gemini" }

func (c *Client) EmbedModel() string { return embedModel }

func (c *Client) EmbedBatchSize() int { return embedBatchSize }

func (c *Client) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	vecs, err := c.EmbedDocuments(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	return vecs[0], nil
}

func (c *Client) EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	if len(texts) > embedBatchSize {
		return nil, fmt.Errorf("lote com %d textos, máximo %d", len(texts), embedBatchSize)
	}
	contents := make([]*genai.Content, len(texts))
	for i, text := range texts {
		contents[i] = genai.NewContentFromText(text, genai.RoleUser)
	}
	dim := embedDim
	result, err := c.inner.Models.EmbedContent(ctx, embedModel, contents, &genai.EmbedContentConfig{
		OutputDimensionality: &dim,
	})
	if err != nil {
		return nil, err
	}
	if result == nil || len(result.Embeddings) != len(texts) {
		got := 0
		if result != nil {
			got = len(result.Embeddings)
		}
		return nil, fmt.Errorf("embedding: esperava %d vetores, veio %d", len(texts), got)
	}
	out := make([][]float32, len(texts))
	for i, emb := range result.Embeddings {
		if emb == nil || len(emb.Values) == 0 {
			return nil, fmt.Errorf("embedding vazio no índice %d", i)
		}
		out[i] = emb.Values
	}
	return out, nil
}

func (c *Client) Rerank(ctx context.Context, query string, documents []string, topN int) ([]model.Rank, error) {
	if len(documents) == 0 {
		return nil, nil
	}
	if topN < 1 || topN > len(documents) {
		topN = len(documents)
	}

	var b strings.Builder
	b.WriteString("Ordene os trechos pela relevância para a pergunta. Devolva só JSON: uma lista de objetos {\"index\":n,\"score\":0.0} do mais relevante para o menos. Use cada índice no máximo uma vez. Score entre 0 e 1.\n\n")
	fmt.Fprintf(&b, "Pergunta: %s\n\n", query)
	for i, doc := range documents {
		fmt.Fprintf(&b, "[%d]\n%s\n\n", i, doc)
	}

	result, err := c.inner.Models.GenerateContent(ctx, chatModel, []*genai.Content{
		genai.NewContentFromText(b.String(), genai.RoleUser),
	}, &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
	})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, fmt.Errorf("rerank vazio")
	}
	return parseRanks(result.Text(), len(documents), topN)
}

func parseRanks(raw string, docCount, topN int) ([]model.Rank, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var items []struct {
		Index int     `json:"index"`
		Score float64 `json:"score"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, fmt.Errorf("rerank json: %w", err)
	}
	ranks := make([]model.Rank, 0, topN)
	seen := make(map[int]bool, len(items))
	for _, item := range items {
		if item.Index < 0 || item.Index >= docCount || seen[item.Index] {
			continue
		}
		seen[item.Index] = true
		ranks = append(ranks, model.Rank{Index: item.Index, Score: item.Score})
		if len(ranks) == topN {
			break
		}
	}
	if len(ranks) == 0 {
		return nil, fmt.Errorf("rerank vazio")
	}
	return ranks, nil
}

func (c *Client) Stream(ctx context.Context, prompt string, onToken func(string) error) error {
	stream := c.inner.Models.GenerateContentStream(ctx, chatModel, []*genai.Content{
		genai.NewContentFromText(prompt, genai.RoleUser),
	}, nil)
	for resp, err := range stream {
		if err != nil {
			return err
		}
		if resp == nil {
			continue
		}
		if text := resp.Text(); text != "" {
			if err := onToken(text); err != nil {
				return err
			}
		}
	}
	return nil
}
