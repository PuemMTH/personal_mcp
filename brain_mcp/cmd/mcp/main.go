package main

import (
	"context"
	"fmt"
	"log"

	"brain_mcp/internal/config"
	"brain_mcp/internal/db"
	"brain_mcp/internal/embedding"
	"brain_mcp/internal/mcp"
	"brain_mcp/internal/repository"
	"brain_mcp/internal/service"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()
	database, err := db.New(ctx, cfg.DB.URL())
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	repo := repository.NewMemoryRepository(database)
	embedder, err := embedding.New()
	if err != nil {
		log.Fatalf("init embedder: %v", err)
	}
	svc := service.NewMemoryService(repo, embedder)
	mcpServer := mcp.NewServer(svc)

	switch cfg.MCP.Transport {
	case "sse":
		addr := fmt.Sprintf("0.0.0.0:%s", cfg.MCP.Port)
		log.Printf("MCP SSE server listening on %s", addr)
		if err := mcpServer.ServeSSE(addr); err != nil {
			log.Fatalf("MCP SSE server error: %v", err)
		}
	default:
		log.Println("MCP stdio server starting")
		if err := mcpServer.ServeStdio(); err != nil {
			log.Fatalf("MCP stdio server error: %v", err)
		}
	}
}
