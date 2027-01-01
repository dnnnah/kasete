package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dnnnah/kasete/api/internal/store"
)

type whisperJSONOutput struct {
	Result struct {
		Language string `json:"language"`
	} `json:"result"`
	Transcription []struct {
		Offsets struct {
			From int64 `json:"from"`
			To   int64 `json:"to"`
		} `json:"offsets"`
		Text string `json:"text"`
	} `json:"transcription"`
}

// ResolveWhisperCLI locates the whisper.cpp CLI binary (whisper-cli or whisper-cpp).
func ResolveWhisperCLI() (string, error) {
	if custom := strings.TrimSpace(os.Getenv("WHISPER_CLI_BIN")); custom != "" {
		if path, err := exec.LookPath(custom); err == nil {
			return path, nil
		}
		if _, err := os.Stat(custom); err == nil {
			return custom, nil
		}
		return "", fmt.Errorf("WHISPER_CLI_BIN no encontrado: %s", custom)
	}

	for _, candidate := range []string{"whisper-cli", "whisper-cpp"} {
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("whisper-cli no está instalado (instala whisper-cpp o define WHISPER_CLI_BIN)")
}

// ResolveModelPath locates a GGML model file for whisper-cli.
func ResolveModelPath(model string) (string, error) {
	if exact := strings.TrimSpace(os.Getenv("WHISPER_MODEL_PATH")); exact != "" {
		if _, err := os.Stat(exact); err == nil {
			return exact, nil
		}
		return "", fmt.Errorf("WHISPER_MODEL_PATH no encontrado: %s", exact)
	}

	name := strings.TrimSpace(model)
	if name == "" {
		name = strings.TrimSpace(os.Getenv("WHISPER_MODEL"))
	}
	if name == "" {
		name = "base"
	}

	if strings.HasSuffix(name, ".bin") {
		if _, err := os.Stat(name); err == nil {
			return name, nil
		}
	}

	fileName := fmt.Sprintf("ggml-%s.bin", name)
	searchDirs := []string{}
	if envDir := strings.TrimSpace(os.Getenv("WHISPER_MODELS_DIR")); envDir != "" {
		searchDirs = append(searchDirs, envDir)
	}
	searchDirs = append(searchDirs, "models", "/data/models", "/usr/local/share/whisper-cpp")
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		searchDirs = append(searchDirs,
			filepath.Join(home, ".cache", "whisper.cpp"),
			filepath.Join(home, ".local", "share", "whisper.cpp"),
		)
	}

	for _, dir := range searchDirs {
		candidate := filepath.Join(dir, fileName)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	return "", fmt.Errorf(
		"modelo GGML %q no encontrado (define WHISPER_MODEL_PATH o WHISPER_MODELS_DIR con %s)",
		name, fileName,
	)
}

// TranscribeAudio runs whisper-cli against a 16kHz mono WAV file and parses its JSON output.
func TranscribeAudio(ctx context.Context, wavPath, model, language string) ([]store.Segment, string, error) {
	cliBin, err := ResolveWhisperCLI()
	if err != nil {
		return nil, "", err
	}
	modelPath, err := ResolveModelPath(model)
	if err != nil {
		return nil, "", err
	}

	outPrefix := wavPath + ".whisper"
	args := []string{
		"-m", modelPath,
		"-f", wavPath,
		"-oj",
		"-of", outPrefix,
	}
	if lang := strings.TrimSpace(language); lang != "" {
		args = append(args, "-l", lang)
	}

	cmd := exec.CommandContext(ctx, cliBin, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, "", fmt.Errorf("whisper-cli failed (%w): %s", err, strings.TrimSpace(stderr.String()))
	}

	jsonBytes, err := os.ReadFile(outPrefix + ".json")
	if err != nil {
		return nil, "", fmt.Errorf("read whisper-cli json output: %w", err)
	}

	return ParseWhisperJSON(jsonBytes, language)
}

// ParseWhisperJSON decodes whisper-cli's `-oj` JSON payload into transcript segments.
func ParseWhisperJSON(raw []byte, fallbackLang string) ([]store.Segment, string, error) {
	var parsed whisperJSONOutput
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, "", fmt.Errorf("parse whisper-cli json: %w", err)
	}

	segments := make([]store.Segment, 0, len(parsed.Transcription))
	for _, item := range parsed.Transcription {
		text := strings.TrimSpace(item.Text)
		if text == "" {
			continue
		}
		startSec := math.Round(float64(item.Offsets.From)) / 1000.0
		endSec := math.Round(float64(item.Offsets.To)) / 1000.0
		segments = append(segments, store.Segment{
			StartSec: startSec,
			EndSec:   endSec,
			Text:     text,
		})
	}

	lang := strings.TrimSpace(parsed.Result.Language)
	if lang == "" {
		lang = strings.TrimSpace(fallbackLang)
	}
	return segments, lang, nil
}
