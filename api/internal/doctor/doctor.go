package doctor

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/dnnnah/kasete/api/internal/config"
)

// ToolStatus describes the availability, version, and install/update command for a runtime dependency.
type ToolStatus struct {
	Name     string `json:"name"`
	OK       bool   `json:"ok"`
	Required bool   `json:"required"`
	Version  string `json:"version,omitempty"`
	Path     string `json:"path,omitempty"`
	Hint     string `json:"hint"`
}

// CheckRuntime inspects yt-dlp, ffmpeg, JS runtime (deno/node/bun), and optional faster-whisper.
func CheckRuntime() []ToolStatus {
	return []ToolStatus{
		checkCommand("yt-dlp", true, []string{"--version"}, "brew install yt-dlp  # actualizar: yt-dlp -U"),
		checkCommand("ffmpeg", true, []string{"-version"}, "brew install ffmpeg  # Linux: sudo apt install ffmpeg"),
		checkJSRuntime(),
		checkWhisper(),
	}
}

func checkCommand(name string, required bool, versionArgs []string, hint string) ToolStatus {
	path, err := exec.LookPath(name)
	if err != nil {
		return ToolStatus{
			Name:     name,
			OK:       false,
			Required: required,
			Hint:     hint,
		}
	}
	return ToolStatus{
		Name:     name,
		OK:       true,
		Required: required,
		Version:  readFirstLineVersion(path, versionArgs...),
		Path:     path,
		Hint:     hint,
	}
}

func checkJSRuntime() ToolStatus {
	hint := "brew install deno  # (o node / bun; recomendado para YouTube)"
	for _, candidate := range []struct {
		bin  string
		args []string
	}{
		{bin: "deno", args: []string{"--version"}},
		{bin: "node", args: []string{"--version"}},
		{bin: "bun", args: []string{"--version"}},
	} {
		if path, err := exec.LookPath(candidate.bin); err == nil {
			return ToolStatus{
				Name:     "js_runtime (" + candidate.bin + ")",
				OK:       true,
				Required: false,
				Version:  readFirstLineVersion(path, candidate.args...),
				Path:     path,
				Hint:     hint,
			}
		}
	}
	return ToolStatus{
		Name:     "js_runtime",
		OK:       false,
		Required: false,
		Hint:     hint,
	}
}

func checkWhisper() ToolStatus {
	hint := "brew install whisper-cpp  # (Metal en Apple Silicon; define WHISPER_MODEL_PATH o WHISPER_MODELS_DIR)"
	if custom := strings.TrimSpace(os.Getenv("WHISPER_CLI_BIN")); custom != "" {
		if path, err := exec.LookPath(custom); err == nil {
			return ToolStatus{
				Name:     "whisper-cli",
				OK:       true,
				Required: false,
				Version:  readFirstLineVersion(path, "--help"),
				Path:     path,
				Hint:     hint,
			}
		}
	}

	for _, bin := range []string{"whisper-cli", "whisper-cpp"} {
		if path, err := exec.LookPath(bin); err == nil {
			return ToolStatus{
				Name:     "whisper-cli",
				OK:       true,
				Required: false,
				Version:  "installed",
				Path:     path,
				Hint:     hint,
			}
		}
	}

	return ToolStatus{
		Name:     "whisper-cli",
		OK:       false,
		Required: false,
		Hint:     hint,
	}
}

func readFirstLineVersion(bin string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, args...).Output()
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if len(line) > 80 {
		line = line[:80]
	}
	return line
}

// RunCLI prints a diagnostic report to stdout and returns a non-zero exit code if required tools are missing.
func RunCLI(cfg config.Config) int {
	fmt.Println("=== Kasete Doctor ===")
	tools := CheckRuntime()
	failures := 0

	for _, t := range tools {
		if t.OK {
			ver := t.Version
			if ver == "" {
				ver = "ok"
			}
			fmt.Printf("[OK]   %-20s %s (%s)\n", t.Name, ver, t.Path)
			continue
		}
		if t.Required {
			fmt.Printf("[FAIL] %-20s no encontrado -> %s\n", t.Name, t.Hint)
			failures++
		} else {
			fmt.Printf("[WARN] %-20s no encontrado (opcional) -> %s\n", t.Name, t.Hint)
		}
	}

	if _, err := os.Stat(".env"); err == nil {
		fmt.Println("[OK]   .env                 presente")
	} else {
		fmt.Println("[INFO] .env                 no existe (opcional: cp .env.example .env)")
	}

	client := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get("http://127.0.0.1:" + cfg.Port + "/health")
	if err == nil {
		_ = resp.Body.Close()
		fmt.Printf("[OK]   api                  respondiendo en http://127.0.0.1:%s/health\n", cfg.Port)
	} else {
		fmt.Printf("[INFO] api                  no está corriendo actualmente en :%s\n", cfg.Port)
	}

	if failures > 0 {
		fmt.Printf("Resultado: %d dependencia(s) requerida(s) faltante(s).\n", failures)
		return 1
	}
	fmt.Println("Resultado: listo para descargar (transcripción local opcional según ADR-0001).")
	return 0
}
