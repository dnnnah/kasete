package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthContract(t *testing.T) {
	srv := newTestServer(t, "")

	for _, path := range []string{"/health", "/api/health"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Fatalf("expected application/json Content-Type, got %q", ct)
			}

			var payload struct {
				Status        string          `json:"status"`
				UptimeSeconds int             `json:"uptime_seconds"`
				Deps          map[string]bool `json:"deps"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatalf("unmarshal health contract: %v", err)
			}
			if payload.Status != "ok" && payload.Status != "degraded" {
				t.Fatalf("unexpected status %q", payload.Status)
			}
			if _, ok := payload.Deps["yt_dlp"]; !ok {
				t.Fatalf("missing deps.yt_dlp")
			}
			if _, ok := payload.Deps["ffmpeg"]; !ok {
				t.Fatalf("missing deps.ffmpeg")
			}
			if _, ok := payload.Deps["sqlite"]; !ok {
				t.Fatalf("missing deps.sqlite")
			}
		})
	}
}

func TestOpenAPIAndDocsContract(t *testing.T) {
	srv := newTestServer(t, "")

	req := httptest.NewRequest(http.MethodGet, "/api/openapi.yaml", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/openapi.yaml, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "openapi: 3.1.0") {
		t.Fatalf("expected OpenAPI 3.1.0 header")
	}
	for _, route := range []string{
		"/health:", "/api/health:", "/api/info:", "/api/download:",
		"/api/progress/{id}:", "/api/file/{id}:",
		"/api/upload:", "/api/media:", "/api/media/{id}:",
		"/api/media/{id}/process:", "/api/media/{id}/export:", "/api/media/{id}/stream:", "/api/search:",
	} {
		if !strings.Contains(rec.Body.String(), route) {
			t.Fatalf("openapi.yaml missing documented route %s", route)
		}
	}

	docsReq := httptest.NewRequest(http.MethodGet, "/api/docs", nil)
	docsRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(docsRec, docsReq)

	if docsRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/docs, got %d", docsRec.Code)
	}
	if ct := docsRec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("expected text/html for /api/docs, got %q", ct)
	}
	if !strings.Contains(docsRec.Body.String(), "/api/openapi.yaml") {
		t.Fatalf("expected Swagger UI to reference /api/openapi.yaml")
	}
}

func TestErrorResponseContract(t *testing.T) {
	srv := newTestServer(t, "")

	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/info", `{"url":"https://invalid.example.com/v"}`},
		{http.MethodPost, "/api/download", `{"url":"https://youtu.be/dQw4w9WgXcQ","preset":"invalid"}`},
		{http.MethodGet, "/api/progress/nonexistent", ""},
		{http.MethodGet, "/api/file/nonexistent", ""},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		var errBody map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
			t.Fatalf("%s %s: expected JSON error object: %v", tc.method, tc.path, err)
		}
		if strings.TrimSpace(errBody["error"]) == "" {
			t.Fatalf("%s %s: expected non-empty error field", tc.method, tc.path)
		}
	}
}
