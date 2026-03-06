package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"brain_mcp/internal/config"
	"brain_mcp/internal/db"
	"brain_mcp/internal/embedding"
	"brain_mcp/internal/handler"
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
	memHandler := handler.NewMemoryHandler(svc)
	router := handler.NewRouter(memHandler)

	addr := fmt.Sprintf("%s:%s", cfg.API.Host, cfg.API.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("API server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down API server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}
