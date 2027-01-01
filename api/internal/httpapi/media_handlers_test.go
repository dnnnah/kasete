package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/dnnnah/kasete/api/internal/store"
)

func TestUploadListGetAndSearchFlow(t *testing.T) {
	srv := newTestServer(t, "")

	// 1. Reject unsupported extension
	var badBuf bytes.Buffer
	badW := multipart.NewWriter(&badBuf)
	fw, _ := badW.CreateFormFile("file", "notes.txt")
	_, _ = fw.Write([]byte("plain text"))
	_ = badW.Close()

	badReq := httptest.NewRequest(http.MethodPost, "/api/upload", &badBuf)
	badReq.Header.Set("Content-Type", badW.FormDataContentType())
	badRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for .txt upload, got %d", badRec.Code)
	}

	// 2. Upload valid .mp3
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", "reunion_equipo.mp3")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("ID3fake-mp3-bytes"))
	_ = mw.WriteField("title", "Reunión de Arquitectura")
	_ = mw.WriteField("language", "es")
	_ = mw.Close()

	upReq := httptest.NewRequest(http.MethodPost, "/api/upload", &buf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(upRec, upReq)

	if upRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", upRec.Code, upRec.Body.String())
	}

	var created store.MediaItem
	if err := json.Unmarshal(upRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created: %v", err)
	}
	if created.ID == "" || created.Status != "queued" || created.SourceType != "upload" {
		t.Fatalf("unexpected created item: %+v", created)
	}
	if _, err := os.Stat(created.FilePath); err != nil {
		t.Fatalf("uploaded file missing at %s: %v", created.FilePath, err)
	}

	// 3. List media
	listReq := httptest.NewRequest(http.MethodGet, "/api/media?status=queued", nil)
	listRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list expected 200, got %d", listRec.Code)
	}
	var listResp struct {
		Items []store.MediaItem `json:"items"`
		Count int               `json:"count"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil || listResp.Count != 1 {
		t.Fatalf("unexpected list response: %+v err=%v", listResp, err)
	}

	// 4. Save segments & verify FTS5 search + GET /api/media/{id}
	if err := srv.store.SaveSegments(context.Background(), created.ID, []store.Segment{
		{StartSec: 0, EndSec: 5, Text: "Definimos el servidor MCP y SQLite FTS5"},
	}); err != nil {
		t.Fatal(err)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/media/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get media expected 200, got %d", getRec.Code)
	}

	searchReq := httptest.NewRequest(http.MethodGet, "/api/search?q=FTS5", nil)
	searchRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(searchRec, searchReq)
	if searchRec.Code != http.StatusOK {
		t.Fatalf("search expected 200, got %d", searchRec.Code)
	}
	var searchResp struct {
		Count int               `json:"count"`
		Hits  []store.SearchHit `json:"hits"`
	}
	if err := json.Unmarshal(searchRec.Body.Bytes(), &searchResp); err != nil || searchResp.Count != 1 {
		t.Fatalf("unexpected search response: %+v err=%v", searchResp, err)
	}

	// 5. Export in md, srt, vtt, json
	for _, fmtName := range []string{"md", "srt", "vtt", "json"} {
		expReq := httptest.NewRequest(http.MethodGet, "/api/media/"+created.ID+"/export?format="+fmtName, nil)
		expRec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(expRec, expReq)
		if expRec.Code != http.StatusOK {
			t.Fatalf("export %s expected 200, got %d", fmtName, expRec.Code)
		}
		if expRec.Body.Len() == 0 {
			t.Fatalf("export %s returned empty body", fmtName)
		}
	}

	// 6. Export invalid format returns 400
	badExpReq := httptest.NewRequest(http.MethodGet, "/api/media/"+created.ID+"/export?format=docx", nil)
	badExpRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(badExpRec, badExpReq)
	if badExpRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid export format, got %d", badExpRec.Code)
	}

	// 7. Process nonexistent media returns 404
	procMissingReq := httptest.NewRequest(http.MethodPost, "/api/media/missing/process", nil)
	procMissingRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(procMissingRec, procMissingReq)
	if procMissingRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing media process, got %d", procMissingRec.Code)
	}

	// 8. Stream supports HTTP Range requests (206 Partial Content) for seeking
	streamReq := httptest.NewRequest(http.MethodGet, "/api/media/"+created.ID+"/stream", nil)
	streamReq.Header.Set("Range", "bytes=0-3")
	streamRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(streamRec, streamReq)
	if streamRec.Code != http.StatusPartialContent {
		t.Fatalf("expected 206 Partial Content for Range stream, got %d", streamRec.Code)
	}
	if got := streamRec.Body.String(); got != "ID3f" {
		t.Fatalf("expected partial bytes 'ID3f', got %q", got)
	}

	// 9. Delete media removes DB record and uploaded file
	delReq := httptest.NewRequest(http.MethodDelete, "/api/media/"+created.ID, nil)
	delRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d", delRec.Code)
	}
	if _, err := os.Stat(created.FilePath); !os.IsNotExist(err) {
		t.Fatalf("expected uploaded file to be removed")
	}
}
