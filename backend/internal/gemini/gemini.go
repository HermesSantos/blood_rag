package gemini

import (
	"context"
	"fmt"

	"google.golang.org/genai"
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
