package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("TEMP_DIR", "")
	t.Setenv("MAX_CONCURRENT_JOBS", "")
	t.Setenv("JOB_TTL_MINUTES", "")
	t.Setenv("ALLOWED_ORIGINS", "")

	cfg := Load()
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.MaxConcurrentJobs != 3 {
		t.Fatalf("expected default MaxConcurrentJobs 3, got %d", cfg.MaxConcurrentJobs)
	}
	if cfg.JobTTL != 20*time.Minute {
		t.Fatalf("expected default JobTTL 20m, got %v", cfg.JobTTL)
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Fatalf("expected 2 default allowed origins, got %v", cfg.AllowedOrigins)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("MAX_CONCURRENT_JOBS", "5")
	t.Setenv("JOB_TTL_MINUTES", "45")
	t.Setenv("ALLOWED_ORIGINS", "https://kasete.app, http://localhost:4321")

	cfg := Load()
	if cfg.Port != "9090" {
		t.Fatalf("expected port 9090, got %s", cfg.Port)
	}
	if cfg.MaxConcurrentJobs != 5 {
		t.Fatalf("expected MaxConcurrentJobs 5, got %d", cfg.MaxConcurrentJobs)
	}
	if cfg.JobTTL != 45*time.Minute {
		t.Fatalf("expected JobTTL 45m, got %v", cfg.JobTTL)
	}
	if len(cfg.AllowedOrigins) != 2 || cfg.AllowedOrigins[0] != "https://kasete.app" {
		t.Fatalf("unexpected AllowedOrigins: %v", cfg.AllowedOrigins)
	}
}
