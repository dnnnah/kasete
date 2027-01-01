package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dnnnah/kasete/api/internal/store"
)

// Options configures a native Go transcription and optional Ollama analysis run.
type Options struct {
	InputPath string
	Model     string
	Language  string
	EnableAI  bool
}

// Result holds the normalized output of a media processing run.
type Result struct {
	Status      string          `json:"status"`
	Language    string          `json:"language"`
	Segments    []store.Segment `json:"segments"`
	Summary     json.RawMessage `json:"summary"`
	Error       string          `json:"error,omitempty"`
	SummaryJSON string          `json:"-"`
}

// Run extracts 16kHz mono audio with ffmpeg, transcribes with whisper-cli,
// and optionally runs Ollama analysis when EnableAI is true.
func Run(ctx context.Context, opts Options) (Result, error) {
	if strings.TrimSpace(opts.InputPath) == "" {
		return Result{}, fmt.Errorf("input path is required")
	}

	tmpDir, err := os.MkdirTemp("", "kasete-worker-*")
	if err != nil {
		return Result{}, fmt.Errorf("create temp worker dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	wavPath := filepath.Join(tmpDir, "audio_16k.wav")
	if err := ExtractAudio16kMono(ctx, opts.InputPath, wavPath); err != nil {
		return Result{}, err
	}

	model := strings.TrimSpace(opts.Model)
	if model == "" {
		model = strings.TrimSpace(os.Getenv("WHISPER_MODEL"))
	}
	if model == "" {
		model = "base"
	}

	segments, detectedLang, err := TranscribeAudio(ctx, wavPath, model, opts.Language)
	if err != nil {
		return Result{}, err
	}

	var summary json.RawMessage
	aiEnabled := opts.EnableAI || strings.EqualFold(strings.TrimSpace(os.Getenv("ENABLE_AI_ANALYSIS")), "true")
	if aiEnabled {
		summary = AnalyzeTranscript(
			ctx,
			segments,
			os.Getenv("OLLAMA_HOST"),
			os.Getenv("OLLAMA_MODEL"),
		)
	}

	res := Result{
		Status:   "ready",
		Language: detectedLang,
		Segments: segments,
		Summary:  summary,
	}
	if len(summary) > 0 && string(summary) != "null" {
		res.SummaryJSON = string(summary)
	}
	return res, nil
}
