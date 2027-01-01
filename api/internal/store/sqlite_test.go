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
