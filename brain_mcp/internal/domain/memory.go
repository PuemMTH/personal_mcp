package domain

import (
	"time"

	"github.com/pgvector/pgvector-go"
)

type Memory struct {
	ID        string          `json:"id"`
	Content   string          `json:"content"`
	Summary   string          `json:"summary,omitempty"`
	Tags      []string        `json:"tags,omitempty"`
	Cmd       string          `json:"cmd,omitempty"`
	Embedding pgvector.Vector `json:"-"`
	Metadata  map[string]any  `json:"metadata,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type CreateMemoryInput struct {
	Content   string         `json:"content"`
	Summary   string         `json:"summary,omitempty"`
	Tags      []string       `json:"tags,omitempty"`
	Cmd       string         `json:"cmd,omitempty"`
	Embedding []float32      `json:"embedding,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

type SearchInput struct {
	Query     string    `json:"query"`
	Embedding []float32 `json:"embedding,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	Limit     int       `json:"limit,omitempty"`
}

type SearchResult struct {
	Memory   *Memory `json:"memory"`
	Distance float64 `json:"distance"`
}
