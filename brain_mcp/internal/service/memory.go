package service

import (
	"context"
	"fmt"

	"brain_mcp/internal/domain"
)

type MemoryRepo interface {
	Create(ctx context.Context, input *domain.CreateMemoryInput) (*domain.Memory, error)
	GetByID(ctx context.Context, id string) (*domain.Memory, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Memory, error)
	SearchBySimilarity(ctx context.Context, input *domain.SearchInput) ([]*domain.SearchResult, error)
	Delete(ctx context.Context, id string) error
}

type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

type MemoryService struct {
	repo    MemoryRepo
	embedder Embedder
}

func NewMemoryService(repo MemoryRepo, embedder Embedder) *MemoryService {
	return &MemoryService{repo: repo, embedder: embedder}
}

func (s *MemoryService) Store(ctx context.Context, input *domain.CreateMemoryInput) (*domain.Memory, error) {
	if input.Content == "" {
		return nil, fmt.Errorf("content is required")
	}

	// Auto-generate embedding from content
	if len(input.Embedding) == 0 && s.embedder != nil {
		vec, err := s.embedder.Embed(ctx, input.Content)
		if err != nil {
			return nil, fmt.Errorf("generate embedding: %w", err)
		}
		input.Embedding = vec
	}

	return s.repo.Create(ctx, input)
}

func (s *MemoryService) Get(ctx context.Context, id string) (*domain.Memory, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *MemoryService) List(ctx context.Context, limit, offset int) ([]*domain.Memory, error) {
	return s.repo.List(ctx, limit, offset)
}

// Search accepts either a text query (auto-embedded) or a pre-computed embedding.
func (s *MemoryService) Search(ctx context.Context, input *domain.SearchInput) ([]*domain.SearchResult, error) {
	if len(input.Embedding) == 0 {
		if input.Query == "" {
			return nil, fmt.Errorf("query or embedding required for semantic search")
		}
		if s.embedder == nil {
			return nil, fmt.Errorf("no embedder configured")
		}
		vec, err := s.embedder.Embed(ctx, input.Query)
		if err != nil {
			return nil, fmt.Errorf("embed query: %w", err)
		}
		input.Embedding = vec
	}
	return s.repo.SearchBySimilarity(ctx, input)
}

func (s *MemoryService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
