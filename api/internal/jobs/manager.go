package jobs

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dnnnah/kasete/api/internal/media"
)

// Status represents the lifecycle state of a download job.
type Status string

const (
	StatusQueued      Status = "queued"
	StatusDownloading Status = "downloading"
	StatusProcessing  Status = "processing"
	StatusReady       Status = "ready"
	StatusError       Status = "error"
)

// Job holds the state and progress of a single download request.
type Job struct {
	ID        string         `json:"id"`
	URL       string         `json:"url"`
	Platform  media.Platform `json:"platform"`
	Preset    media.PresetID `json:"preset"`
	Status    Status         `json:"status"`
	Progress  float64        `json:"progress"`
	Speed     string         `json:"speed,omitempty"`
	ETA       string         `json:"eta,omitempty"`
	Message   string         `json:"message"`
	Filename  string         `json:"filename,omitempty"`
	FilePath  string         `json:"-"`
	Error     string         `json:"error,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// Manager coordinates concurrent download jobs, SSE subscribers, and temp cleanup.
type Manager struct {
	tempDir     string
	mediaDir    string
	cookiesPath string
	ttl         time.Duration
	sem         chan struct{}

	mu      sync.RWMutex
	jobs    map[string]*Job
	subs    map[string]map[chan Job]struct{}
	onReady func(Job)
}

// SetMediaDir configures a persistent directory where completed downloads are moved
// before being marked ready, keeping them safe from temporary TTL cleanup.
func (m *Manager) SetMediaDir(dir string) {
	m.mu.Lock()
	m.mediaDir = strings.TrimSpace(dir)
	m.mu.Unlock()
}

// SetOnReady registers an optional callback invoked when a download completes.
func (m *Manager) SetOnReady(fn func(Job)) {
	m.mu.Lock()
	m.onReady = fn
	m.mu.Unlock()
}

// NewManager creates a download job manager.
func NewManager(tempDir, cookiesPath string, maxConcurrent int, ttl time.Duration) *Manager {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	return &Manager{
		tempDir:     tempDir,
		cookiesPath: cookiesPath,
		ttl:         ttl,
		sem:         make(chan struct{}, maxConcurrent),
		jobs:        make(map[string]*Job),
		subs:        make(map[string]map[chan Job]struct{}),
	}
}

// IsValidPreset checks whether preset is a supported PresetID.
func IsValidPreset(preset media.PresetID) bool {
	switch preset {
	case media.PresetBestVideo,
		media.Preset1080p,
		media.Preset720p,
		media.Preset480p,
		media.PresetMP3_320,
		media.PresetMP3_192,
		media.PresetM4A,
		media.PresetThumbnail:
		return true
	default:
		return false
	}
}

// Create enqueues a new download job and starts processing asynchronously.
func (m *Manager) Create(mediaURL string, platform media.Platform, preset media.PresetID) (Job, error) {
	if preset == "" {
		preset = media.PresetBestVideo
	}
	if !IsValidPreset(preset) {
		return Job{}, fmt.Errorf("formato no soportado: %s", preset)
	}

	id, err := randomID()
	if err != nil {
		return Job{}, err
	}

	now := time.Now()
	job := &Job{
		ID:        id,
		URL:       mediaURL,
		Platform:  platform,
		Preset:    preset,
		Status:    StatusQueued,
		Progress:  0,
		Message:   "En cola...",
		CreatedAt: now,
		UpdatedAt: now,
	}

	m.mu.Lock()
	m.jobs[id] = job
	m.mu.Unlock()

	go m.runJob(id)
	return *job, nil
}

// Get returns a copy of a job by ID.
func (m *Manager) Get(id string) (Job, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	j, ok := m.jobs[id]
	if !ok {
		return Job{}, false
	}
	return *j, true
}

// Subscribe registers a listener channel for updates to a job.
func (m *Manager) Subscribe(id string) (<-chan Job, func(), bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	j, ok := m.jobs[id]
	if !ok {
		return nil, nil, false
	}

	ch := make(chan Job, 16)
	if m.subs[id] == nil {
		m.subs[id] = make(map[chan Job]struct{})
	}
	m.subs[id][ch] = struct{}{}
	ch <- *j

	cancel := func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if listeners, exists := m.subs[id]; exists {
			delete(listeners, ch)
			if len(listeners) == 0 {
				delete(m.subs, id)
			}
		}
		close(ch)
	}

	return ch, cancel, true
}

// StartCleanup periodically removes expired jobs and their temporary directories.
func (m *Manager) StartCleanup(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.cleanupExpired()
		}
	}
}

func (m *Manager) cleanupExpired() {
	cutoff := time.Now().Add(-m.ttl)
	var expiredDirs []string

	m.mu.Lock()
	for id, j := range m.jobs {
		if j.UpdatedAt.Before(cutoff) && (j.Status == StatusReady || j.Status == StatusError) {
			expiredDirs = append(expiredDirs, filepath.Join(m.tempDir, id))
			delete(m.jobs, id)
		}
	}
	m.mu.Unlock()

	for _, dir := range expiredDirs {
		_ = os.RemoveAll(dir)
	}
}

func (m *Manager) updateJob(id string, mutate func(*Job)) {
	m.mu.Lock()
	j, ok := m.jobs[id]
	if !ok {
		m.mu.Unlock()
		return
	}
	mutate(j)
	j.UpdatedAt = time.Now()
	snapshot := *j
	listeners := make([]chan Job, 0, len(m.subs[id]))
	for ch := range m.subs[id] {
		listeners = append(listeners, ch)
	}
	m.mu.Unlock()

	for _, ch := range listeners {
		select {
		case ch <- snapshot:
		default:
		}
	}
}

func (m *Manager) runJob(id string) {
	m.sem <- struct{}{}
	defer func() { <-m.sem }()

	job, ok := m.Get(id)
	if !ok {
		return
	}

	jobDir := filepath.Join(m.tempDir, id)
	if err := os.MkdirAll(jobDir, 0o755); err != nil {
		m.failJob(id, "no se pudo preparar el directorio temporal")
		return
	}

	m.updateJob(id, func(j *Job) {
		j.Status = StatusDownloading
		j.Progress = 2
		j.Message = "Conectando con la fuente..."
	})

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	args := buildYTDLPArgs(job.URL, job.Preset, jobDir, m.cookiesPath)
	cmd := exec.CommandContext(ctx, "yt-dlp", args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		m.failJob(id, "no se pudo iniciar el proceso de descarga")
		return
	}
	cmd.Stderr = cmd.Stdout

	if err := cmd.Start(); err != nil {
		m.failJob(id, fmt.Sprintf("error iniciando yt-dlp: %v", err))
		return
	}

	var lastLine string
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		lastLine = line
		m.applyProgressLine(id, line)
	}

	if err := cmd.Wait(); err != nil {
		msg := "la descarga falló"
		if lastLine != "" {
			msg = lastLine
		}
		m.failJob(id, msg)
		return
	}

	filePath, filename, err := findOutputFile(jobDir)
	if err != nil {
		m.failJob(id, "descarga finalizada pero no se encontró el archivo resultante")
		return
	}

	m.mu.RLock()
	mediaDir := m.mediaDir
	m.mu.RUnlock()
	if mediaDir != "" {
		if err := os.MkdirAll(mediaDir, 0o755); err != nil {
			m.failJob(id, "no se pudo preparar el directorio persistente de media")
			return
		}
		destPath := filepath.Join(mediaDir, id+"_"+filename)
		if err := moveFile(filePath, destPath); err != nil {
			m.failJob(id, "no se pudo mover el archivo a la biblioteca persistente")
			return
		}
		filePath = destPath
	}

	m.updateJob(id, func(j *Job) {
		j.Status = StatusReady
		j.Progress = 100
		j.Speed = ""
		j.ETA = ""
		j.Message = "Listo para descargar"
		j.FilePath = filePath
		j.Filename = filename
	})

	m.mu.RLock()
	onReady := m.onReady
	m.mu.RUnlock()
	if onReady != nil {
		if completed, ok := m.Get(id); ok {
			onReady(completed)
		}
	}
}

func (m *Manager) failJob(id, errMsg string) {
	m.updateJob(id, func(j *Job) {
		j.Status = StatusError
		j.Error = errMsg
		j.Message = "Error en la descarga"
	})
}

func (m *Manager) applyProgressLine(id, line string) {
	if pct, speed, eta, ok := parseProgressLine(line); ok {
		m.updateJob(id, func(j *Job) {
			j.Status = StatusDownloading
			if pct > j.Progress {
				j.Progress = pct
			}
			j.Speed = speed
			j.ETA = eta
			j.Message = fmt.Sprintf("Descargando %.0f%%", pct)
		})
		return
	}

	if strings.Contains(line, "[Merger]") || strings.Contains(line, "[ExtractAudio]") || strings.Contains(line, "[VideoConvertor]") {
		m.updateJob(id, func(j *Job) {
			j.Status = StatusProcessing
			if j.Progress < 95 {
				j.Progress = 95
			}
			j.Speed = ""
			j.ETA = ""
			j.Message = "Procesando con ffmpeg..."
		})
	}
}

var progressRe = regexp.MustCompile(`kasete:\s*([0-9]+(?:\.[0-9]+)?)%\|([^|]*)\|(.*)`)

func parseProgressLine(line string) (float64, string, string, bool) {
	matches := progressRe.FindStringSubmatch(line)
	if len(matches) != 4 {
		return 0, "", "", false
	}
	pct, err := strconv.ParseFloat(strings.TrimSpace(matches[1]), 64)
	if err != nil {
		return 0, "", "", false
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 99 {
		pct = 99
	}
	speed := strings.TrimSpace(matches[2])
	if speed == "NA" || speed == "Unknown" {
		speed = ""
	}
	eta := strings.TrimSpace(matches[3])
	if eta == "NA" || eta == "Unknown" {
		eta = ""
	}
	return pct, speed, eta, true
}

func buildYTDLPArgs(mediaURL string, preset media.PresetID, jobDir, cookiesPath string) []string {
	outputTemplate := filepath.Join(jobDir, "%(title).120B.%(ext)s")
	args := []string{
		"--no-playlist",
		"--no-warnings",
		"--newline",
		"--restrict-filenames",
		"--concurrent-fragments", "4",
		"--http-chunk-size", "10M",
		"--retries", "3",
		"--fragment-retries", "3",
		"--progress-template", "download:kasete:%(progress._percent_str)s|%(progress._speed_str)s|%(progress._eta_str)s",
		"-o", outputTemplate,
	}
	args = append(args, media.JSRuntimeArgs()...)

	if cookiesPath != "" {
		args = append(args, "--cookies", cookiesPath)
	}

	switch preset {
	case media.PresetBestVideo:
		args = append(args, "-f", "bv*[ext=mp4]+ba[ext=m4a]/bv*+ba/b[ext=mp4]/b", "--merge-output-format", "mp4")
	case media.Preset1080p:
		args = append(args, "-f", "bv*[height<=1080][ext=mp4]+ba[ext=m4a]/bv*[height<=1080]+ba/b[height<=1080]/b", "--merge-output-format", "mp4")
	case media.Preset720p:
		args = append(args, "-f", "bv*[height<=720][ext=mp4]+ba[ext=m4a]/bv*[height<=720]+ba/b[height<=720]/b", "--merge-output-format", "mp4")
	case media.Preset480p:
		args = append(args, "-f", "bv*[height<=480][ext=mp4]+ba[ext=m4a]/bv*[height<=480]+ba/b[height<=480]/b", "--merge-output-format", "mp4")
	case media.PresetMP3_320:
		args = append(args, "-f", "ba[ext=m4a]/ba/b", "-x", "--audio-format", "mp3", "--audio-quality", "320K")
	case media.PresetMP3_192:
		args = append(args, "-f", "ba[ext=m4a]/ba/b", "-x", "--audio-format", "mp3", "--audio-quality", "192K")
	case media.PresetM4A:
		args = append(args, "-f", "ba[ext=m4a]/ba/b", "-x", "--audio-format", "m4a", "--audio-quality", "0")
	case media.PresetThumbnail:
		args = append(args, "--write-thumbnail", "--convert-thumbnails", "jpg", "--skip-download")
	}

	args = append(args, mediaURL)
	return args
}

func findOutputFile(jobDir string) (string, string, error) {
	entries, err := os.ReadDir(jobDir)
	if err != nil {
		return "", "", err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".part") || strings.HasSuffix(name, ".ytdl") {
			continue
		}
		return filepath.Join(jobDir, name), name, nil
	}
	return "", "", fmt.Errorf("no output file in %s", jobDir)
}

func randomID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// moveFile renames src to dst and falls back to copy+remove when moving across filesystems.
func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return os.Remove(src)
}
