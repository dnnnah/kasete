package worker

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ExtractAudio16kMono extracts and normalizes audio to 16kHz mono PCM s16le WAV using ffmpeg.
func ExtractAudio16kMono(ctx context.Context, inputPath, outputWAV string) error {
	if _, err := os.Stat(inputPath); err != nil {
		return fmt.Errorf("input media not found: %s", inputPath)
	}

	if err := os.MkdirAll(filepath.Dir(outputWAV), 0o755); err != nil {
		return fmt.Errorf("create wav parent dir: %w", err)
	}

	cmd := exec.CommandContext(
		ctx,
		"ffmpeg",
		"-y",
		"-i", inputPath,
		"-vn",
		"-ac", "1",
		"-ar", "16000",
		"-c:a", "pcm_s16le",
		outputWAV,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg failed (%w): %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
