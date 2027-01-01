package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dnnnah/kasete/api/internal/store"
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
	uploadDir := filepath.Join(s.cfg.TempDir, "uploads")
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

func newMediaID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(int64(os.Getpid()), 16)
	}
	return hex.EncodeToString(b[:])
}
