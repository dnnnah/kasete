package worker

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dnnnah/kasete/api/internal/store"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestChunkSegments(t *testing.T) {
	segments := []store.Segment{
		{StartSec: 0, EndSec: 2, Text: "uno dos tres"},
		{StartSec: 2, EndSec: 4, Text: "cuatro cinco seis"},
		{StartSec: 4, EndSec: 6, Text: "siete ocho nueve"},
	}

	chunks := ChunkSegments(segments, 8)
	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks with small word budget, got %d", len(chunks))
	}
}

func TestParseWhisperJSON(t *testing.T) {
	payload := []byte(`{
		"result": {"language": "es"},
		"transcription": [
			{"offsets": {"from": 0, "to": 2500}, "text": " Hola mundo "},
			{"offsets": {"from": 2500, "to": 3000}, "text": "   "},
			{"offsets": {"from": 3000, "to": 5250}, "text": "Adiós"}
		]
	}`)

	segs, lang, err := ParseWhisperJSON(payload, "en")
	if err != nil {
		t.Fatalf("ParseWhisperJSON error: %v", err)
	}
	if lang != "es" {
		t.Fatalf("expected language es, got %q", lang)
	}
	if len(segs) != 2 {
		t.Fatalf("expected 2 non-empty segments, got %d", len(segs))
	}
	if segs[0].StartSec != 0 || segs[0].EndSec != 2.5 || segs[0].Text != "Hola mundo" {
		t.Fatalf("unexpected first segment: %+v", segs[0])
	}
	if segs[1].StartSec != 3 || segs[1].EndSec != 5.25 || segs[1].Text != "Adiós" {
		t.Fatalf("unexpected second segment: %+v", segs[1])
	}
}

func TestAnalyzeTranscriptWithMockOllamaAndFallback(t *testing.T) {
	mockClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body, _ := json.Marshal(map[string]string{
				"response": `{"executive_summary":"Resumen ok","chapters":[],"key_concepts":["go"],"action_items":[]}`,
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(string(body))),
				Header:     make(http.Header),
			}, nil
		}),
	}

	segs := []store.Segment{{StartSec: 0, EndSec: 5, Text: "Prueba de análisis en Go"}}
	raw := analyzeTranscriptWithClient(context.Background(), segs, "http://ollama.local", "qwen2.5:7b", mockClient)
	if len(raw) == 0 {
		t.Fatal("expected non-empty summary from mock Ollama")
	}

	failClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return nil, errors.New("connection refused")
		}),
	}
	// ADR-0001: unreachable Ollama must return nil cleanly
	unavailable := analyzeTranscriptWithClient(context.Background(), segs, "http://ollama.local", "qwen2.5:7b", failClient)
	if unavailable != nil {
		t.Fatalf("expected nil when Ollama is unavailable, got %s", string(unavailable))
	}
}

func TestExtractAudioMissingInput(t *testing.T) {
	err := ExtractAudio16kMono(context.Background(), filepath.Join(t.TempDir(), "missing.mp4"), filepath.Join(t.TempDir(), "out.wav"))
	if err == nil {
		t.Fatal("expected error for missing input media")
	}
}
