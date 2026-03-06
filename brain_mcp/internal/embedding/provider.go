package embedding

import (
	"context"
	"fmt"
	"os"
)

// Provider is the common interface for all embedding backends.
type Provider interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// New returns the embedding provider based on EMBEDDING_PROVIDER env var.
// Defaults to "ollama" if not set.
func New() (Provider, error) {
	provider := os.Getenv("EMBEDDING_PROVIDER")
	if provider == "" {
		provider = "ollama"
	}

	switch provider {
	case "ollama":
		return NewOllamaClient(), nil
	case "openai":
		key := os.Getenv("OPENAI_API_KEY")
		if key == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY is required for openai provider")
		}
		return NewClient(), nil
	default:
		return nil, fmt.Errorf("unknown EMBEDDING_PROVIDER: %s (use 'ollama' or 'openai')", provider)
	}
}
