package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration for the kasete API server.
type Config struct {
	Port                        string
	TempDir                     string
	MediaDir                    string
	DBPath                      string
	StaticDir                   string
	MaxConcurrentJobs           int
	MaxConcurrentTranscriptions int
	JobTTL                      time.Duration
	CookiesPath                 string
	AllowedOrigins              []string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	ttlMinutes := envInt("JOB_TTL_MINUTES", 20)
	if ttlMinutes < 1 {
		ttlMinutes = 20
	}

	maxJobs := envInt("MAX_CONCURRENT_JOBS", 3)
	if maxJobs < 1 {
		maxJobs = 3
	}

	maxTranscriptions := envInt("MAX_CONCURRENT_TRANSCRIPTIONS", 1)
	if maxTranscriptions < 1 {
		maxTranscriptions = 1
	}

	originsRaw := envString("ALLOWED_ORIGINS", "http://localhost:4321,http://localhost:8080")
	var origins []string
	for _, item := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	tempDir := envString("TEMP_DIR", "/tmp/kasete")
	mediaDir := envString("MEDIA_DIR", filepath.Join(tempDir, "media"))

	return Config{
		Port:                        envString("PORT", "8080"),
		TempDir:                     tempDir,
		MediaDir:                    mediaDir,
		DBPath:                      envString("DB_PATH", filepath.Join(tempDir, "kasete.db")),
		StaticDir:                   strings.TrimSpace(os.Getenv("STATIC_DIR")),
		MaxConcurrentJobs:           maxJobs,
		MaxConcurrentTranscriptions: maxTranscriptions,
		JobTTL:                      time.Duration(ttlMinutes) * time.Minute,
		CookiesPath:                 strings.TrimSpace(os.Getenv("YTDLP_COOKIES_PATH")),
		AllowedOrigins:              origins,
	}
}

func envString(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func envInt(key string, fallback int) int {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return parsed
}
