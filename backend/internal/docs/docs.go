package docs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const maxChunk = 2000

type File struct {
	Path    string
	URL     string
	Content string
}

func Fetch(ctx context.Context, token string) ([]File, error) {
	client := &http.Client{Timeout: 45 * time.Second}
	paths, err := list(ctx, client, token)
	if err != nil {
		return nil, err
	}

	files := make([]File, 0, len(paths))
	for _, path := range paths {
		body, err := get(ctx, client, token, "https://raw.githubusercontent.com/anomalyco/blood/dev/"+path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		files = append(files, File{
			Path:    path,
			URL:     "https://github.com/anomalyco/blood/blob/dev/" + path,
			Content: body,
		})
	}
	return files, nil
}

func Split(content string) []string {
	content = strings.TrimSpace(strings.ReplaceAll(content, "\r\n", "\n"))
	if content == "" {
		return nil
	}
	if utf8.RuneCountInString(content) <= maxChunk {
		return []string{content}
	}

	var (
		out     []string
		current []string
		size    int
	)
	flush := func() {
		text := strings.TrimSpace(strings.Join(current, "\n\n"))
		if text != "" {
			out = append(out, text)
		}
		current = current[:0]
		size = 0
	}

	for _, block := range strings.Split(content, "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		n := utf8.RuneCountInString(block)
		if n > maxChunk {
			flush()
			runes := []rune(block)
			for start := 0; start < len(runes); start += maxChunk {
				end := start + maxChunk
				if end > len(runes) {
					end = len(runes)
				}
				out = append(out, string(runes[start:end]))
			}
			continue
		}
		if size > 0 && size+n+2 > maxChunk {
			flush()
		}
		current = append(current, block)
		size += n + 2
	}
	flush()
	return out
}

func list(ctx context.Context, client *http.Client, token string) ([]string, error) {
	body, err := get(ctx, client, token, "https://api.github.com/repos/anomalyco/blood/git/trees/dev?recursive=1")
	if err != nil {
		return nil, err
	}
	var payload struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range payload.Tree {
		if entry.Type == "blob" && isDoc(entry.Path) {
			paths = append(paths, entry.Path)
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("nenhum arquivo de documentação encontrado")
	}
	return paths, nil
}

func isDoc(path string) bool {
	switch {
	case path == "README.md":
		return true
	case strings.HasPrefix(path, "docs/guide/") && strings.HasSuffix(path, ".md"):
		return true
	case strings.HasPrefix(path, "skills/blood/") && (strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".blood")):
		return true
	default:
		return false
	}
}

func get(ctx context.Context, client *http.Client, token, rawURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "rag-blood")
	req.Header.Set("Accept", "application/vnd.github+json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if msg == "" {
			return "", fmt.Errorf("status %d", resp.StatusCode)
		}
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, msg)
	}
	return string(body), nil
}
