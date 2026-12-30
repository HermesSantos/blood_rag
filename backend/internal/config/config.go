package config

import (
	"os"
	"strings"
)

const (
	ProviderGemini = "gemini"
	ProviderCohere = "cohere"
)

type Config struct {
	HTTPAddr     string
	DatabaseURL  string
	Provider     string
	GeminiAPIKey string
	CohereAPIKey string
	GitHubToken  string
}

func Load() Config {
	geminiKey := os.Getenv("GEMINI_API_KEY")
	cohereKey := os.Getenv("COHERE_API_KEY")
	return Config{
		HTTPAddr:     env("HTTP_ADDR", ":8080"),
		DatabaseURL:  env("DATABASE_URL", "postgres://rag:rag@localhost:5432/rag_blood?sslmode=disable"),
		Provider:     resolveProvider(os.Getenv("LLM_PROVIDER"), geminiKey, cohereKey),
		GeminiAPIKey: geminiKey,
		CohereAPIKey: cohereKey,
		GitHubToken:  os.Getenv("GITHUB_TOKEN"),
	}
}

func resolveProvider(explicit, geminiKey, cohereKey string) string {
	switch strings.ToLower(strings.TrimSpace(explicit)) {
	case ProviderGemini, ProviderCohere:
		return strings.ToLower(strings.TrimSpace(explicit))
	case "":
		if geminiKey != "" {
			return ProviderGemini
		}
		if cohereKey != "" {
			return ProviderCohere
		}
		return ProviderGemini
	default:
		return strings.ToLower(strings.TrimSpace(explicit))
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
