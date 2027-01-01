package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/dnnnah/kasete/api/internal/config"
	"github.com/dnnnah/kasete/api/internal/doctor"
	"github.com/dnnnah/kasete/api/internal/httpapi"
	"github.com/dnnnah/kasete/api/internal/jobs"
	"github.com/dnnnah/kasete/api/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg := config.Load()

	if len(os.Args) > 1 && os.Args[1] == "doctor" {
		os.Exit(doctor.RunCLI(cfg))
	}

	if err := os.MkdirAll(cfg.TempDir, 0o755); err != nil {
		slog.Error("failed to create temp dir", "temp_dir", cfg.TempDir, "error", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(cfg.MediaDir, 0o755); err != nil {
		slog.Error("failed to create media dir", "media_dir", cfg.MediaDir, "error", err)
		os.Exit(1)
	}

	mediaStore, err := store.Open(cfg.DBPath)
	if err != nil {
		slog.Error("failed to open sqlite store", "db_path", cfg.DBPath, "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := mediaStore.Close(); err != nil {
			slog.Error("failed to close sqlite store", "error", err)
		}
	}()

	if recovered, err := mediaStore.FailStaleTranscriptions(context.Background()); err != nil {
		slog.Error("failed to recover stale transcriptions", "error", err)
	} else if recovered > 0 {
		slog.Warn("recovered stale transcriptions on startup", "count", recovered)
	}

	rootCtx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignals()

	manager := jobs.NewManager(cfg.TempDir, cfg.CookiesPath, cfg.MaxConcurrentJobs, cfg.JobTTL)
	manager.SetMediaDir(cfg.MediaDir)
	manager.SetOnReady(func(job jobs.Job) {
		title := strings.TrimSuffix(job.Filename, filepath.Ext(job.Filename))
		if title == "" {
			title = job.URL
		}
		if err := mediaStore.UpsertMedia(context.Background(), store.MediaItem{
			ID:         job.ID,
			SourceType: "url",
			Source:     job.URL,
			Title:      title,
			Platform:   string(job.Platform),
			Preset:     string(job.Preset),
			Status:     "ready",
			Progress:   100,
			FilePath:   job.FilePath,
			Filename:   job.Filename,
		}); err != nil {
			slog.Error("failed to persist downloaded media", "job_id", job.ID, "error", err)
		}
	})
	go manager.StartCleanup(rootCtx)

	srv := httpapi.NewServer(cfg, manager, mediaStore)
	srv.SetBaseContext(rootCtx)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("kasete API listening", "port", cfg.Port, "max_concurrent_jobs", cfg.MaxConcurrentJobs)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-rootCtx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown error", "error", err)
	}
}
