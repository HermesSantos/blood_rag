package cohere

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"rag-blood/backend/internal/model"
)

const (
	baseURL         = "https://api.cohere.com"
	chatModel       = "command-a-plus-05-2026"
	embedIndexModel = "embed-v5.0-pro"
	embedQueryModel = "embed-v5.0-fast"
	embedDim        = 768
	embedBatchSize  = 96
	rerankModel     = "rerank-v5.0-fast"
)

type Client struct {
	apiKey string
	http   *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *Client) Name() string { return "cohere" }

func (c *Client) EmbedModel() string { return embedIndexModel }

func (c *Client) EmbedBatchSize() int { return embedBatchSize }

func (c *Client) EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error) {
	return c.embed(ctx, embedIndexModel, "search_document", texts)
}

func (c *Client) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	vecs, err := c.embed(ctx, embedQueryModel, "search_query", []string{text})
	if err != nil {
		return nil, err
	}
	return vecs[0], nil
}

func (c *Client) embed(ctx context.Context, model, inputType string, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	if len(texts) > embedBatchSize {
		return nil, fmt.Errorf("lote com %d textos, máximo %d", len(texts), embedBatchSize)
	}
	payload := map[string]any{
		"model":            model,
		"texts":            texts,
		"input_type":       inputType,
		"embedding_types":  []string{"float"},
		"output_dimension": embedDim,
	}
	var result struct {
		Embeddings struct {
			Float [][]float64 `json:"float"`
		} `json:"embeddings"`
	}
	if err := c.postJSON(ctx, "/v2/embed", payload, &result); err != nil {
		return nil, err
	}
	return vectorsFromFloats(result.Embeddings.Float, len(texts))
}

func vectorsFromFloats(src [][]float64, want int) ([][]float32, error) {
	if len(src) != want {
		return nil, fmt.Errorf("embedding: esperava %d vetores, veio %d", want, len(src))
	}
	out := make([][]float32, len(src))
	for i, row := range src {
		if len(row) != embedDim {
			return nil, fmt.Errorf("embedding com %d dimensões, esperado %d", len(row), embedDim)
		}
		vec := make([]float32, len(row))
		for j, v := range row {
			vec[j] = float32(v)
		}
		out[i] = vec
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
	payload := map[string]any{
		"model":     rerankModel,
		"query":     query,
		"documents": documents,
		"top_n":     topN,
	}
	var result struct {
		Results []struct {
			Index          int     `json:"index"`
			RelevanceScore float64 `json:"relevance_score"`
		} `json:"results"`
	}
	if err := c.postJSON(ctx, "/v2/rerank", payload, &result); err != nil {
		return nil, err
	}
	ranks := make([]model.Rank, 0, len(result.Results))
	seen := make(map[int]bool, len(result.Results))
	for _, item := range result.Results {
		if item.Index < 0 || item.Index >= len(documents) || seen[item.Index] {
			continue
		}
		seen[item.Index] = true
		ranks = append(ranks, model.Rank{Index: item.Index, Score: item.RelevanceScore})
	}
	if len(ranks) == 0 {
		return nil, fmt.Errorf("rerank vazio")
	}
	return ranks, nil
}

func (c *Client) Stream(ctx context.Context, prompt string, onToken func(string) error) error {
	payload := map[string]any{
		"model":  chatModel,
		"stream": true,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v2/chat", bytes.NewReader(body))
	if err != nil {
		return err
	}
	c.setHeaders(req)
	req.Header.Set("Accept", "text/event-stream")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return readAPIError(resp)
	}
	return readStream(resp.Body, onToken)
}

func (c *Client) postJSON(ctx context.Context, path string, payload any, dest any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	c.setHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return readAPIError(resp)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Client-Name", "rag-blood")
}

func readAPIError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = resp.Status
	}
	return fmt.Errorf("cohere: %s", msg)
}

type streamEvent struct {
	Type  string `json:"type"`
	Delta *struct {
		Message *struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	} `json:"delta"`
}

func readStream(r io.Reader, onToken func(string) error) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") || strings.HasPrefix(line, "event:") {
			continue
		}
		payload := line
		if strings.HasPrefix(line, "data:") {
			payload = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		}
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var event streamEvent
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			return fmt.Errorf("cohere stream: %w", err)
		}
		if event.Type != "content-delta" || event.Delta == nil || event.Delta.Message == nil {
			continue
		}
		if text := contentText(event.Delta.Message.Content); text != "" {
			if err := onToken(text); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}

func contentText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return ""
	}
	var content struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		return ""
	}
	return content.Text
}
