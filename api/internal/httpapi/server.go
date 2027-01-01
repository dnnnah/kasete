package httpapi

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dnnnah/kasete/api/internal/config"
	"github.com/dnnnah/kasete/api/internal/doctor"
	"github.com/dnnnah/kasete/api/internal/jobs"
	"github.com/dnnnah/kasete/api/internal/media"
	"github.com/dnnnah/kasete/api/internal/store"
	"github.com/dnnnah/kasete/api/internal/webassets"
)

//go:embed openapi.yaml
var openAPISpec []byte

// Server wires HTTP routes and middleware for kasete.
type Server struct {
	cfg           config.Config
	manager       *jobs.Manager
	store         *store.Store
	mux           *http.ServeMux
	startedAt     time.Time
	transcribeSem chan struct{}
	baseCtx       context.Context
}

// NewServer constructs a configured HTTP server handler.
func NewServer(cfg config.Config, manager *jobs.Manager, mediaStore *store.Store) *Server {
	maxTranscriptions := cfg.MaxConcurrentTranscriptions
	if maxTranscriptions < 1 {
		maxTranscriptions = 1
	}
	s := &Server{
		cfg:           cfg,
		manager:       manager,
		store:         mediaStore,
		mux:           http.NewServeMux(),
		startedAt:     time.Now(),
		transcribeSem: make(chan struct{}, maxTranscriptions),
		baseCtx:       context.Background(),
	}
	s.routes()
	return s
}

// SetBaseContext sets the parent context for background worker tasks (e.g. shutdown signal).
func (s *Server) SetBaseContext(ctx context.Context) {
	if ctx != nil {
		s.baseCtx = ctx
	}
}

func (s *Server) Handler() http.Handler {
	return s.withRequestLog(s.withCORS(s.mux))
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/openapi.yaml", s.handleOpenAPI)
	s.mux.HandleFunc("GET /api/docs", s.handleDocs)
	s.mux.HandleFunc("POST /api/info", s.handleInfo)
	s.mux.HandleFunc("POST /api/download", s.handleDownload)
	s.mux.HandleFunc("GET /api/progress/{id}", s.handleProgress)
	s.mux.HandleFunc("GET /api/file/{id}", s.handleFile)
	s.mux.HandleFunc("POST /api/upload", s.handleUpload)
	s.mux.HandleFunc("GET /api/media", s.handleListMedia)
	s.mux.HandleFunc("GET /api/media/{id}", s.handleGetMedia)
	s.mux.HandleFunc("DELETE /api/media/{id}", s.handleDeleteMedia)
	s.mux.HandleFunc("POST /api/media/{id}/process", s.handleProcessMedia)
	s.mux.HandleFunc("GET /api/media/{id}/export", s.handleExportMedia)
	s.mux.HandleFunc("GET /api/media/{id}/stream", s.handleStreamMedia)
	s.mux.HandleFunc("GET /api/search", s.handleSearch)

	if s.cfg.StaticDir != "" {
		s.mountSPA(os.DirFS(s.cfg.StaticDir))
	} else if embeddedFS, ok := webassets.FS(); ok {
		s.mountSPA(embeddedFS)
	}
}

func (s *Server) mountSPA(fsys fs.FS) {
	fileServer := http.FileServer(http.FS(fsys))
	s.mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(r.URL.Path)), "/")
		if clean == "" || clean == "." {
			serveFSFile(w, r, fsys, "index.html")
			return
		}
		if info, err := fs.Stat(fsys, clean); err == nil {
			if !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
			idx := clean + "/index.html"
			if _, err := fs.Stat(fsys, idx); err == nil {
				serveFSFile(w, r, fsys, idx)
				return
			}
		}
		serveFSFile(w, r, fsys, "index.html")
	})
}

func serveFSFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ytdlpOK := media.CheckBinary("yt-dlp")
	ffmpegOK := media.CheckBinary("ffmpeg")
	sqliteOK := s.store != nil && s.store.Ping(r.Context()) == nil
	tools := doctor.CheckRuntime()

	whisperOK := false
	for _, t := range tools {
		if t.Name == "whisper-cli" {
			whisperOK = t.OK
			break
		}
	}

	status := "ok"
	if !ytdlpOK || !ffmpegOK || !sqliteOK {
		status = "degraded"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":         status,
		"uptime_seconds": int(time.Since(s.startedAt).Seconds()),
		"deps": map[string]bool{
			"yt_dlp": ytdlpOK,
			"ffmpeg": ffmpegOK,
			"sqlite": sqliteOK,
		},
		"capabilities": map[string]bool{
			"download":   ytdlpOK && ffmpegOK,
			"transcribe": whisperOK,
		},
		"tools": tools,
	})
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(openAPISpec)
}

func (s *Server) handleDocs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprint(w, `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Kasete API — Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({ url: "/api/openapi.yaml", dom_id: "#swagger-ui" });
  </script>
</body>
</html>`)
}

type infoRequest struct {
	URL string `json:"url"`
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	var req infoRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "cuerpo JSON inválido")
		return
	}

	cleanURL, platform, err := media.ValidateMediaURL(req.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	info, err := media.FetchInfo(r.Context(), cleanURL, platform, s.cfg.CookiesPath)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, info)
}

type downloadRequest struct {
	URL    string         `json:"url"`
	Preset media.PresetID `json:"preset"`
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	var req downloadRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "cuerpo JSON inválido")
		return
	}

	cleanURL, platform, err := media.ValidateMediaURL(req.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	job, err := s.manager.Create(cleanURL, platform, req.Preset)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusAccepted, job)
}

func (s *Server) handleProgress(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ch, cancel, ok := s.manager.Subscribe(id)
	if !ok {
		writeError(w, http.StatusNotFound, "trabajo no encontrado")
		return
	}
	defer cancel()

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming no soportado")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	keepAlive := time.NewTicker(15 * time.Second)
	defer keepAlive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepAlive.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case job, open := <-ch:
			if !open {
				return
			}
			data, _ := json.Marshal(job)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
			if job.Status == jobs.StatusReady || job.Status == jobs.StatusError {
				return
			}
		}
	}
}

func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	job, ok := s.manager.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "trabajo no encontrado")
		return
	}
	if job.Status != jobs.StatusReady || job.FilePath == "" {
		writeError(w, http.StatusConflict, "el archivo aún no está listo")
		return
	}

	safeName := sanitizeHeaderFilename(filepath.Base(job.Filename))
	if safeName == "" {
		safeName = job.ID
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeName))
	http.ServeFile(w, r, job.FilePath)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *Server) withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && s.isOriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) isOriginAllowed(origin string) bool {
	for _, allowed := range s.cfg.AllowedOrigins {
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
