package export

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dnnnah/kasete/api/internal/store"
)

func TestExportFormats(t *testing.T) {
	item := store.MediaItem{
		ID:          "m1",
		Source:      "demo.mp3",
		Title:       "Charla Local",
		Language:    "es",
		SummaryJSON: `{"executive_summary":"Resumen breve"}`,
	}
	segs := []store.Segment{
		{StartSec: 0.5, EndSec: 3.25, Text: "Primera línea"},
		{StartSec: 65.0, EndSec: 70.0, Text: "Segunda línea"},
	}

	md := ToMarkdown(item, segs)
	if !strings.Contains(md, "# Charla Local") || !strings.Contains(md, "Resumen breve") || !strings.Contains(md, "[01:05]") {
		t.Fatalf("unexpected markdown:\n%s", md)
	}

	srt := ToSRT(segs)
	if !strings.Contains(srt, "00:00:00,500 --> 00:00:03,250") {
		t.Fatalf("unexpected srt:\n%s", srt)
	}

	vtt := ToVTT(segs)
	if !strings.HasPrefix(vtt, "WEBVTT") || !strings.Contains(vtt, "00:01:05.000 --> 00:01:10.000") {
		t.Fatalf("unexpected vtt:\n%s", vtt)
	}

	rawJSON, err := ToJSON(item, segs)
	if err != nil {
		t.Fatalf("to json: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(rawJSON, &parsed); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if _, ok := parsed["summary"]; !ok {
		t.Fatalf("expected summary in exported json")
	}
}
