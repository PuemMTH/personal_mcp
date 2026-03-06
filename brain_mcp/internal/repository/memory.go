package repository

import (
	"context"
	"fmt"

	"brain_mcp/internal/db"
	"brain_mcp/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
)

type MemoryRepository struct {
	db *db.DB
}

func NewMemoryRepository(database *db.DB) *MemoryRepository {
	return &MemoryRepository{db: database}
}

func (r *MemoryRepository) Create(ctx context.Context, input *domain.CreateMemoryInput) (*domain.Memory, error) {
	var embedding interface{}
	if len(input.Embedding) > 0 {
		embedding = pgvector.NewVector(input.Embedding)
	}

	row := r.db.Pool.QueryRow(ctx, `
		INSERT INTO memories (content, summary, tags, cmd, embedding, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, content, summary, tags, cmd, metadata, created_at, updated_at
	`, input.Content, input.Summary, input.Tags, input.Cmd, embedding, input.Metadata)

	return scanMemory(row)
}

func (r *MemoryRepository) GetByID(ctx context.Context, id string) (*domain.Memory, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT id, content, summary, tags, cmd, metadata, created_at, updated_at
		FROM memories WHERE id = $1
	`, id)

	m, err := scanMemory(row)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("memory %s not found", id)
	}
	return m, err
}

func (r *MemoryRepository) List(ctx context.Context, limit, offset int) ([]*domain.Memory, error) {
	if limit <= 0 {
		limit = 20
	}

	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, content, summary, tags, cmd, metadata, created_at, updated_at
		FROM memories
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list memories: %w", err)
	}
	defer rows.Close()

	return collectMemories(rows)
}

func (r *MemoryRepository) SearchBySimilarity(ctx context.Context, input *domain.SearchInput) ([]*domain.SearchResult, error) {
	if len(input.Embedding) == 0 {
		return nil, fmt.Errorf("embedding required for similarity search")
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 5
	}

	vec := pgvector.NewVector(input.Embedding)

	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, content, summary, tags, cmd, metadata, created_at, updated_at,
		       (embedding <=> $1) AS distance
		FROM memories
		WHERE embedding IS NOT NULL
		ORDER BY embedding <=> $1
		LIMIT $2
	`, vec, limit)
	if err != nil {
		return nil, fmt.Errorf("similarity search: %w", err)
	}
	defer rows.Close()

	var results []*domain.SearchResult
	for rows.Next() {
		m := &domain.Memory{}
		var cmd *string
		var distance float64
		if err := rows.Scan(
			&m.ID, &m.Content, &m.Summary, &m.Tags, &cmd,
			&m.Metadata, &m.CreatedAt, &m.UpdatedAt,
			&distance,
		); err != nil {
			return nil, err
		}
		if cmd != nil {
			m.Cmd = *cmd
		}
		results = append(results, &domain.SearchResult{Memory: m, Distance: distance})
	}
	return results, rows.Err()
}

func (r *MemoryRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Pool.Exec(ctx, `DELETE FROM memories WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete memory: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("memory %s not found", id)
	}
	return nil
}

func scanMemory(row pgx.Row) (*domain.Memory, error) {
	m := &domain.Memory{}
	var cmd *string
	err := row.Scan(
		&m.ID, &m.Content, &m.Summary, &m.Tags, &cmd,
		&m.Metadata, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan memory: %w", err)
	}
	if cmd != nil {
		m.Cmd = *cmd
	}
	return m, nil
}

func collectMemories(rows pgx.Rows) ([]*domain.Memory, error) {
	var memories []*domain.Memory
	for rows.Next() {
		m := &domain.Memory{}
		var cmd *string
		if err := rows.Scan(
			&m.ID, &m.Content, &m.Summary, &m.Tags, &cmd,
			&m.Metadata, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if cmd != nil {
			m.Cmd = *cmd
		}
		memories = append(memories, m)
	}
	return memories, rows.Err()
}
