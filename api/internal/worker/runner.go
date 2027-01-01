package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dnnnah/kasete/api/internal/store"
)

// Options configures a Python worker transcription/analysis run.
type Options struct {
	InputPath string
	Model     string
	Language  string
	EnableAI  bool
}

// Result holds parsed output from `python3 -m kasete_worker`.
type Result struct {
	Status      string          `json:"status"`
	Language    string          `json:"language"`
	Segments    []store.Segment `json:"segments"`
	Summary     json.RawMessage `json:"summary"`
	Error       string          `json:"error,omitempty"`
	SummaryJSON string          `json:"-"`
}

// Run executes the Python worker CLI and parses its JSON output.
func Run(ctx context.Context, opts Options) (Result, error) {
	if strings.TrimSpace(opts.InputPath) == "" {
		return Result{}, fmt.Errorf("input path is required")
	}

	args := []string{"-m", "kasete_worker", "--input", opts.InputPath}
	if strings.TrimSpace(opts.Model) != "" {
		args = append(args, "--model", opts.Model)
	}
	if strings.TrimSpace(opts.Language) != "" {
		args = append(args, "--language", opts.Language)
	}
	if opts.EnableAI {
		args = append(args, "--enable-ai")
	}

	workerDir := resolveWorkerDir()
	pythonBin := resolvePythonBin(workerDir)

	cmd := exec.CommandContext(ctx, pythonBin, args...)
	if workerDir != "" {
		cmd.Dir = workerDir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return Result{}, fmt.Errorf("worker failed: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}

	var res Result
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		return Result{}, fmt.Errorf("invalid worker json: %w", err)
	}
	if len(res.Summary) > 0 && string(res.Summary) != "null" {
		res.SummaryJSON = string(res.Summary)
	}
	return res, nil
}

func resolvePythonBin(workerDir string) string {
	if env := strings.TrimSpace(os.Getenv("KASETE_PYTHON")); env != "" {
		return env
	}
	if workerDir != "" {
		for _, venvPy := range []string{
			filepath.Join(workerDir, ".venv", "bin", "python3"),
			filepath.Join(workerDir, ".venv", "Scripts", "python.exe"),
		} {
			if _, err := os.Stat(venvPy); err == nil {
				return venvPy
			}
		}
	}
	return "python3"
}

func resolveWorkerDir() string {
	if env := strings.TrimSpace(os.Getenv("WORKER_DIR")); env != "" {
		return env
	}
	for _, candidate := range []string{"worker", "../worker", "../../worker"} {
		if info, err := os.Stat(filepath.Join(candidate, "kasete_worker")); err == nil && info.IsDir() {
			return candidate
		}
	}
	return ""
}
