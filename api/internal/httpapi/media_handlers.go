package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dnnnah/kasete/api/internal/export"
	"github.com/dnnnah/kasete/api/internal/store"
	"github.com/dnnnah/kasete/api/internal/worker"
)

const maxUploadBytes = 512 << 20 // 512 MiB

var allowedUploadExts = map[string]bool{
	".mp4": true,
	".mkv": true,
	".mp3": true,
	".wav": true,
	".m4a": true,
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "almacenamiento SQLite no disponible")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "formulario multipart inválido o archivo demasiado grande")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "campo 'file' requerido")
		return
	}
	defer file.Close()

	baseName := filepath.Base(header.Filename)
	ext := strings.ToLower(filepath.Ext(baseName))
	if !allowedUploadExts[ext] {
		writeError(w, http.StatusBadRequest, "extensión no soportada (usa .mp4, .mkv, .mp3, .wav, .m4a)")
		return
	}

	id := newMediaID()
	uploadDir := s.cfg.MediaDir
	if uploadDir == "" {
		uploadDir = filepath.Join(s.cfg.TempDir, "uploads")
	}
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo preparar directorio de subida")
		return
	}

	safeName := strings.ReplaceAll(baseName, " ", "_")
	destPath := filepath.Join(uploadDir, id+"_"+safeName)
	dst, err := os.Create(destPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo guardar el archivo")
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		_ = dst.Close()
		_ = os.Remove(destPath)
		writeError(w, http.StatusInternalServerError, "error al escribir archivo subido")
		return
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(destPath)
		writeError(w, http.StatusInternalServerError, "error al cerrar archivo subido")
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		title = strings.TrimSuffix(baseName, filepath.Ext(baseName))
	}

	item := store.MediaItem{
		ID:         id,
		SourceType: "upload",
		Source:     baseName,
		Title:      title,
		Status:     "queued",
		Progress:   0,
		FilePath:   destPath,
		Filename:   baseName,
		Language:   strings.TrimSpace(r.FormValue("language")),
	}
	if err := s.store.UpsertMedia(r.Context(), item); err != nil {
		_ = os.Remove(destPath)
		writeError(w, http.StatusInternalServerError, "no se pudo registrar el recurso en SQLite")
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleListMedia(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "almacenamiento SQLite no disponible")
		return
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, err := s.store.ListMedia(r.Context(), status, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error al listar biblioteca")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	})
}

func (s *Server) handleGetMedia(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "almacenamiento SQLite no disponible")
		return
	}

	id := r.PathValue("id")
	item, ok, err := s.store.GetMedia(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error al consultar recurso")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "recurso no encontrado")
		return
	}

	segments, err := s.store.GetSegments(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error al consultar transcripción")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"media":    item,
		"segments": segments,
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "almacenamiento SQLite no disponible")
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "parámetro 'q' requerido")
		return
	}

	mediaID := strings.TrimSpace(r.URL.Query().Get("media_id"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	hits, err := s.store.Search(r.Context(), q, mediaID, limit)
	if err != nil {
		writeError(w, http.StatusBadRequest, "consulta FTS5 inválida")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"query": q,
		"hits":  hits,
		"count": len(hits),
	})
}

type processRequest struct {
	Model    string `json:"model"`
	Language string `json:"language"`
	EnableAI bool   `json:"enable_ai"`
}

func (s *Server) handleProcessMedia(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "almacenamiento SQLite no disponible")
		return
	}

	id := r.PathValue("id")
	item, ok, err := s.store.GetMedia(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error al consultar recurso")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "recurso no encontrado")
		return
	}
	if strings.TrimSpace(item.FilePath) == "" {
		writeError(w, http.StatusConflict, "el recurso aún no tiene archivo local asociado")
		return
	}

	var req processRequest
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req)
	}
	if req.Language == "" {
		req.Language = item.Language
	}

	item.Status = "transcribing"
	item.Progress = 10
	item.Error = ""
	if err := s.store.UpsertMedia(r.Context(), item); err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo actualizar estado")
		return
	}

	go func(mediaItem store.MediaItem, opts worker.Options) {
		baseCtx := s.baseCtx
		if baseCtx == nil {
			baseCtx = context.Background()
		}

		select {
		case s.transcribeSem <- struct{}{}:
			defer func() { <-s.transcribeSem }()
		case <-baseCtx.Done():
			mediaItem.Status = "error"
			mediaItem.Error = "transcripción cancelada por cierre del servidor"
			saveCtx, saveCancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer saveCancel()
			_ = s.store.UpsertMedia(saveCtx, mediaItem)
			return
		}

		ctx, cancel := context.WithTimeout(baseCtx, 30*time.Minute)
		defer cancel()

		res, err := worker.Run(ctx, opts)
		if err != nil {
			slog.Error("worker_process_failed", "media_id", mediaItem.ID, "error", err)
			mediaItem.Status = "error"
			mediaItem.Error = err.Error()
			saveCtx, saveCancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer saveCancel()
			_ = s.store.UpsertMedia(saveCtx, mediaItem)
			return
		}

		saveCtx, saveCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer saveCancel()

		if err := s.store.SaveSegments(saveCtx, mediaItem.ID, res.Segments); err != nil {
			slog.Error("save_segments_failed", "media_id", mediaItem.ID, "error", err)
			mediaItem.Status = "error"
			mediaItem.Error = err.Error()
			_ = s.store.UpsertMedia(saveCtx, mediaItem)
			return
		}

		if res.Language != "" {
			mediaItem.Language = res.Language
		}
		mediaItem.SummaryJSON = res.SummaryJSON
		mediaItem.Status = "ready"
		mediaItem.Progress = 100
		_ = s.store.UpsertMedia(saveCtx, mediaItem)
	}(item, worker.Options{
		InputPath: item.FilePath,
		Model:     req.Model,
		Language:  req.Language,
		EnableAI:  req.EnableAI,
	})

	writeJSON(w, http.StatusAccepted, item)
}

func (s *Server) handleExportMedia(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "almacenamiento SQLite no disponible")
		return
	}

	id := r.PathValue("id")
	item, ok, err := s.store.GetMedia(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error al consultar recurso")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "recurso no encontrado")
		return
	}

	segments, err := s.store.GetSegments(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error al consultar transcripción")
		return
	}

	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "md"
	}

	baseName := sanitizeHeaderFilename(strings.TrimSuffix(filepath.Base(item.Filename), filepath.Ext(item.Filename)))
	if baseName == "" {
		baseName = item.ID
	}

	switch format {
	case "md", "markdown":
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.md"`, baseName))
		_, _ = w.Write([]byte(export.ToMarkdown(item, segments)))
	case "srt":
		w.Header().Set("Content-Type", "application/x-subrip; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.srt"`, baseName))
		_, _ = w.Write([]byte(export.ToSRT(segments)))
	case "vtt":
		w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.vtt"`, baseName))
		_, _ = w.Write([]byte(export.ToVTT(segments)))
	case "json":
		raw, err := export.ToJSON(item, segments)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "error al serializar JSON")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.json"`, baseName))
		_, _ = w.Write(raw)
	default:
		writeError(w, http.StatusBadRequest, "formato no soportado (usa md, srt, vtt o json)")
	}
}

func (s *Server) handleStreamMedia(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "almacenamiento SQLite no disponible")
		return
	}

	id := r.PathValue("id")
	item, ok, err := s.store.GetMedia(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error al consultar recurso")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "recurso no encontrado")
		return
	}
	if strings.TrimSpace(item.FilePath) == "" {
		writeError(w, http.StatusNotFound, "archivo multimedia no disponible")
		return
	}

	http.ServeFile(w, r, item.FilePath)
}

func (s *Server) handleDeleteMedia(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "almacenamiento SQLite no disponible")
		return
	}

	id := r.PathValue("id")
	item, ok, err := s.store.GetMedia(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error al consultar recurso")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "recurso no encontrado")
		return
	}

	if err := s.store.DeleteMedia(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo eliminar el recurso")
		return
	}

	if (item.SourceType == "upload" || item.SourceType == "url") && item.FilePath != "" {
		_ = os.Remove(item.FilePath)
	}

	writeJSON(w, http.StatusOK, map[string]string{"deleted": id})
}

func newMediaID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(int64(os.Getpid()), 16)
	}
	return hex.EncodeToString(b[:])
}

// sanitizeHeaderFilename removes characters that could break or inject Content-Disposition headers.
func sanitizeHeaderFilename(name string) string {
	replacer := strings.NewReplacer(`"`, "", "\r", "", "\n", "", ";", "")
	return strings.TrimSpace(replacer.Replace(name))
}
