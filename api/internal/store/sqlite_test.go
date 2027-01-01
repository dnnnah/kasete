package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestSQLiteStoreAndFTS5(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "kasete.db")

	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	if err := st.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	item1 := MediaItem{
		ID:         "m1",
		SourceType: "upload",
		Source:     "podcast.mp3",
		Title:      "Podcast de Arquitectura",
		Status:     "ready",
		Progress:   100,
		Filename:   "podcast.mp3",
	}
	item2 := MediaItem{
		ID:         "m2",
		SourceType: "url",
		Source:     "https://youtu.be/abc12345678",
		Title:      "Charla de SQLite",
		Platform:   "youtube",
		Status:     "queued",
		Progress:   0,
	}

	if err := st.UpsertMedia(ctx, item1); err != nil {
		t.Fatalf("upsert m1: %v", err)
	}
	if err := st.UpsertMedia(ctx, item2); err != nil {
		t.Fatalf("upsert m2: %v", err)
	}

	got, ok, err := st.GetMedia(ctx, "m1")
	if err != nil || !ok {
		t.Fatalf("get m1: ok=%v err=%v", ok, err)
	}
	if got.Title != item1.Title || got.Status != "ready" {
		t.Fatalf("unexpected item1: %+v", got)
	}

	readyList, err := st.ListMedia(ctx, "ready", 10)
	if err != nil {
		t.Fatalf("list ready: %v", err)
	}
	if len(readyList) != 1 || readyList[0].ID != "m1" {
		t.Fatalf("unexpected ready list: %+v", readyList)
	}

	err = st.SaveSegments(ctx, "m1", []Segment{
		{StartSec: 0.0, EndSec: 4.5, Text: "Bienvenidos al episodio sobre privacidad local"},
		{StartSec: 4.5, EndSec: 9.2, Text: "Hoy hablamos de SQLite FTS5 y whisper"},
	})
	if err != nil {
		t.Fatalf("save segments: %v", err)
	}

	segs, err := st.GetSegments(ctx, "m1")
	if err != nil || len(segs) != 2 {
		t.Fatalf("get segments: len=%d err=%v", len(segs), err)
	}

	hits, err := st.Search(ctx, "privacidad", "", 10)
	if err != nil {
		t.Fatalf("fts search: %v", err)
	}
	if len(hits) != 1 || hits[0].MediaID != "m1" || hits[0].StartSec != 0.0 {
		t.Fatalf("unexpected search hits: %+v", hits)
	}

	scopedHits, err := st.Search(ctx, "whisper", "m2", 10)
	if err != nil {
		t.Fatalf("scoped fts search: %v", err)
	}
	if len(scopedHits) != 0 {
		t.Fatalf("expected 0 hits for m2, got %d", len(scopedHits))
	}
}

func TestSearchFTS5Sanitization(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "fts_sanitize.db")

	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	if err := st.UpsertMedia(ctx, MediaItem{
		ID:         "m-fts",
		SourceType: "upload",
		Source:     "demo.mp3",
		Title:      "Demo FTS5",
		Status:     "ready",
		Progress:   100,
		Filename:   "demo.mp3",
	}); err != nil {
		t.Fatalf("upsert media: %v", err)
	}

	if err := st.SaveSegments(ctx, "m-fts", []Segment{
		{StartSec: 0, EndSec: 5, Text: "Descarga con yt-dlp y enfoque local-first"},
		{StartSec: 5, EndSec: 10, Text: "Servidor en http://localhost:8080 listo"},
	}); err != nil {
		t.Fatalf("save segments: %v", err)
	}

	queries := []struct {
		q        string
		wantHits int
	}{
		{q: "yt-dlp", wantHits: 1},
		{q: "local-first", wantHits: 1},
		{q: "http://localhost:8080", wantHits: 1},
		{q: `"yt-dlp" (local-first)`, wantHits: 1},
		{q: `"privacidad" OR (yt-dlp)`, wantHits: 0},
		{q: "foo:bar -baz * (test)", wantHits: 0},
		{q: "--- \"\" :", wantHits: 0},
	}

	for _, tc := range queries {
		hits, err := st.Search(ctx, tc.q, "", 10)
		if err != nil {
			t.Fatalf("Search(%q) returned error: %v", tc.q, err)
		}
		if len(hits) != tc.wantHits {
			t.Fatalf("Search(%q): got %d hits, want %d", tc.q, len(hits), tc.wantHits)
		}
	}
}

func TestFailStaleTranscriptions(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "stale.db")

	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	for _, item := range []MediaItem{
		{ID: "stuck", SourceType: "upload", Source: "a.mp3", Title: "A", Status: "transcribing", Progress: 10},
		{ID: "done", SourceType: "upload", Source: "b.mp3", Title: "B", Status: "ready", Progress: 100},
	} {
		if err := st.UpsertMedia(ctx, item); err != nil {
			t.Fatalf("upsert %s: %v", item.ID, err)
		}
	}

	affected, err := st.FailStaleTranscriptions(ctx)
	if err != nil {
		t.Fatalf("FailStaleTranscriptions: %v", err)
	}
	if affected != 1 {
		t.Fatalf("expected 1 affected row, got %d", affected)
	}

	stuck, ok, err := st.GetMedia(ctx, "stuck")
	if err != nil || !ok {
		t.Fatalf("get stuck: ok=%v err=%v", ok, err)
	}
	if stuck.Status != "error" || stuck.Error == "" {
		t.Fatalf("expected stuck item to be marked error, got %+v", stuck)
	}

	done, ok, err := st.GetMedia(ctx, "done")
	if err != nil || !ok {
		t.Fatalf("get done: ok=%v err=%v", ok, err)
	}
	if done.Status != "ready" {
		t.Fatalf("expected ready item unchanged, got %+v", done)
	}
}
