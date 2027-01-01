package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dnnnah/kasete/api/internal/config"
	"github.com/dnnnah/kasete/api/internal/jobs"
	"github.com/dnnnah/kasete/api/internal/store"
)

func newTestServer(t *testing.T, staticDir string) *Server {
	t.Helper()
	tempDir := t.TempDir()
	cfg := config.Config{
		Port:              "8080",
		TempDir:           tempDir,
		DBPath:            filepath.Join(tempDir, "test.db"),
		StaticDir:         staticDir,
		MaxConcurrentJobs: 2,
		JobTTL:            10 * time.Minute,
		AllowedOrigins:    []string{"http://localhost:4321"},
	}
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open test sqlite store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	mgr := jobs.NewManager(cfg.TempDir, "", cfg.MaxConcurrentJobs, cfg.JobTTL)
	return NewServer(cfg, mgr, st)
}

func TestHealthEndpoint(t *testing.T) {
	srv := newTestServer(t, "")
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if _, ok := body["status"]; !ok {
		t.Fatalf("expected status field in health response")
	}
}

func TestInfoAndDownloadValidation(t *testing.T) {
	srv := newTestServer(t, "")

	cases := []struct {
		name   string
		path   string
		body   string
		status int
	}{
		{"info bad json", "/api/info", "{", http.StatusBadRequest},
		{"info unsupported host", "/api/info", `{"url":"https://example.com/v.mp4"}`, http.StatusBadRequest},
		{"download unsupported host", "/api/download", `{"url":"https://example.com/v.mp4","preset":"best"}`, http.StatusBadRequest},
		{"download invalid preset", "/api/download", `{"url":"https://youtu.be/dQw4w9WgXcQ","preset":"avi"}`, http.StatusBadRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewBufferString(tc.body))
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("expected %d, got %d (%s)", tc.status, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestProgressAndFileNotFound(t *testing.T) {
	srv := newTestServer(t, "")

	for _, path := range []string{"/api/progress/missing", "/api/file/missing"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: expected 404, got %d", path, rec.Code)
		}
	}
}

func TestCORSPreflight(t *testing.T) {
	srv := newTestServer(t, "")
	req := httptest.NewRequest(http.MethodOptions, "/api/info", nil)
	req.Header.Set("Origin", "http://localhost:4321")
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:4321" {
		t.Fatalf("expected CORS header, got %q", got)
	}
}

func TestStaticServingE2E(t *testing.T) {
	staticDir := t.TempDir()
	html := "<!doctype html><html><body><h1>kasete</h1></body></html>"
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}

	srv := newTestServer(t, staticDir)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "kasete") {
		t.Fatalf("expected index.html content")
	}
}
