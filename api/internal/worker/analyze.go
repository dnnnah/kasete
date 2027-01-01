package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dnnnah/kasete/api/internal/store"
)

// ChunkSegments groups timestamped segments into word-bounded chunks for local LLMs.
func ChunkSegments(segments []store.Segment, maxWords int) []string {
	if maxWords <= 0 {
		maxWords = 2400
	}
	var chunks []string
	var currentLines []string
	currentWords := 0

	for _, seg := range segments {
		line := fmt.Sprintf("[%.1fs - %.1fs] %s", seg.StartSec, seg.EndSec, seg.Text)
		words := len(strings.Fields(line))
		if len(currentLines) > 0 && currentWords+words > maxWords {
			chunks = append(chunks, strings.Join(currentLines, "\n"))
			currentLines = nil
			currentWords = 0
		}
		currentLines = append(currentLines, line)
		currentWords += words
	}

	if len(currentLines) > 0 {
		chunks = append(chunks, strings.Join(currentLines, "\n"))
	}
	return chunks
}

// AnalyzeTranscript optionally summarizes transcript segments via Ollama.
// Following ADR-0001, it returns nil cleanly when Ollama is unavailable or fails.
func AnalyzeTranscript(ctx context.Context, segments []store.Segment, host, model string) json.RawMessage {
	return analyzeTranscriptWithClient(ctx, segments, host, model, http.DefaultClient)
}

func analyzeTranscriptWithClient(ctx context.Context, segments []store.Segment, host, model string, client *http.Client) json.RawMessage {
	if len(segments) == 0 {
		return nil
	}
	if strings.TrimSpace(host) == "" {
		host = "http://localhost:11434"
	}
	if strings.TrimSpace(model) == "" {
		model = "qwen2.5:7b"
	}
	if client == nil {
		client = http.DefaultClient
	}

	chunks := ChunkSegments(segments, 2400)
	partialNotes := make([]string, 0, len(chunks))

	for idx, chunk := range chunks {
		prompt := fmt.Sprintf(
			"Resume brevemente en español los puntos clave de este bloque de transcripción "+
				"(bloque %d/%d). Responde JSON con la clave 'summary'.\n\n%s",
			idx+1, len(chunks), chunk,
		)
		raw, err := ollamaGenerate(ctx, client, host, model, prompt)
		if err != nil {
			return nil
		}
		partialNotes = append(partialNotes, raw)
	}

	finalPrompt := "Genera un análisis estructurado en español basado en estas notas. " +
		"Responde exclusivamente JSON con las claves: " +
		"'executive_summary' (string), 'chapters' (lista de {title, start_sec}), " +
		"'key_concepts' (lista de strings) y 'action_items' (lista de strings).\n\n" +
		strings.Join(partialNotes, "\n")

	finalRaw, err := ollamaGenerate(ctx, client, host, model, finalPrompt)
	if err != nil {
		return nil
	}

	var obj map[string]any
	if err := json.Unmarshal([]byte(finalRaw), &obj); err != nil || obj == nil {
		return nil
	}
	normalized, err := json.Marshal(obj)
	if err != nil {
		return nil
	}
	return normalized
}

func ollamaGenerate(ctx context.Context, client *http.Client, host, model, prompt string) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	bodyBytes, err := json.Marshal(map[string]any{
		"model":  model,
		"prompt": prompt,
		"stream": false,
		"format": "json",
	})
	if err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(host, "/") + "/api/generate"
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("ollama HTTP %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}

	var parsed struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	return strings.TrimSpace(parsed.Response), nil
}
