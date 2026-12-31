package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dnnnah/kasete/api/internal/config"
	"github.com/dnnnah/kasete/api/internal/httpapi"
	"github.com/dnnnah/kasete/api/internal/jobs"
)

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(cfg.TempDir, 0o755); err != nil {
		log.Fatalf("failed to create temp dir %s: %v", cfg.TempDir, err)
	}

	rootCtx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignals()

	manager := jobs.NewManager(cfg.TempDir, cfg.CookiesPath, cfg.MaxConcurrentJobs, cfg.JobTTL)
	go manager.StartCleanup(rootCtx)

	srv := httpapi.NewServer(cfg, manager)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("kasete API listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-rootCtx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
