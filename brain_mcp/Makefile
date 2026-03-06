.PHONY: help dev up down build migrate lint test tidy ollama-pull monitor

OLLAMA_MODEL ?= nomic-embed-text

# Default target
help:
	@echo "brain_mcp — available targets:"
	@echo ""
	@echo "  dev-db       Start postgres + ollama in Docker (dev mode)"
	@echo "  ollama-pull  Pull embedding model into ollama container"
	@echo "  dev-api      Run API server locally (requires dev-db)"
	@echo "  dev-mcp      Run MCP stdio server locally (requires dev-db)"
	@echo "  migrate      Run DB migrations"
	@echo "  migrate-down Roll back last migration"
	@echo "  up           Start all services via docker-compose"
	@echo "  down         Stop all services"
	@echo "  build        Build all Docker images"
	@echo "  tidy         go mod tidy"
	@echo "  lint         golangci-lint run"
	@echo "  test         go test ./..."
	@echo "  monitor      Start monitoring dashboard container (dev mode)"

# ── Development ──────────────────────────────────────────────────────────────

dev-db:
	docker compose -f docker-compose.dev.yml up -d
	@echo "Waiting for ollama to be ready..."
	@until docker exec brain_mcp-ollama-1 ollama list > /dev/null 2>&1; do sleep 1; done
	@echo "PostgreSQL + Ollama ready"

ollama-pull:
	docker exec brain_mcp-ollama-1 ollama pull $(OLLAMA_MODEL)
	@echo "Model $(OLLAMA_MODEL) ready"

dev-api: dev-db
	OLLAMA_BASE_URL=http://localhost:11434 go run ./cmd/api

dev-mcp: dev-db
	OLLAMA_BASE_URL=http://localhost:11434 go run ./cmd/mcp

monitor:
	docker compose -f docker-compose.dev.yml up -d monitoring --build
	@echo "Monitoring dashboard: http://localhost:$${MONITOR_PORT:-3000}"

# ── Migrations ────────────────────────────────────────────────────────────────

migrate:
	@which migrate > /dev/null || (echo "Install golang-migrate: brew install golang-migrate" && exit 1)
	migrate -path ./migrations -database "$(shell grep DB_URL .env | cut -d= -f2)" up

migrate-down:
	migrate -path ./migrations -database "$(shell grep DB_URL .env | cut -d= -f2)" down 1

# ── Production Docker ─────────────────────────────────────────────────────────

up:
	docker compose up -d --build

down:
	docker compose down

build:
	docker compose build

# ── Quality ───────────────────────────────────────────────────────────────────

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

test:
	go test -v -race ./...
