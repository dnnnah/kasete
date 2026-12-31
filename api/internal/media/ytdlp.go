package media

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// PresetID identifies a download preset exposed to the UI.
type PresetID string

const (
	PresetBestVideo PresetID = "best"
	Preset1080p     PresetID = "1080p"
	Preset720p      PresetID = "720p"
	Preset480p      PresetID = "480p"
	PresetMP3_320   PresetID = "mp3_320"
	PresetMP3_192   PresetID = "mp3_192"
	PresetM4A       PresetID = "m4a"
	PresetThumbnail PresetID = "thumbnail"
)

// DownloadOption describes an available preset for a fetched media item.
type DownloadOption struct {
	ID          PresetID `json:"id"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Kind        string   `json:"kind"` // "video" | "audio" | "image"
	Ext         string   `json:"ext"`
	Default     bool     `json:"default,omitempty"`
}

// Info holds normalized metadata returned by /api/info.
type Info struct {
	URL       string           `json:"url"`
	Platform  Platform         `json:"platform"`
	Title     string           `json:"title"`
	Author    string           `json:"author"`
	Duration  float64          `json:"duration"`
	Thumbnail string           `json:"thumbnail"`
	Options   []DownloadOption `json:"options"`
}

type ytdlpRawInfo struct {
	Title     string  `json:"title"`
	Uploader  string  `json:"uploader"`
	Channel   string  `json:"channel"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	Formats   []struct {
		Height int    `json:"height"`
		VCodec string `json:"vcodec"`
	} `json:"formats"`
}

// DefaultOptions builds the preset list, always marking the highest video quality as default.
func DefaultOptions(maxHeight int, hasThumbnail bool) []DownloadOption {
	bestLabel := "Máxima calidad disponible"
	if maxHeight >= 2160 {
		bestLabel = "Máxima calidad (hasta 4K)"
	} else if maxHeight >= 1080 {
		bestLabel = "Máxima calidad (1080p+)"
	} else if maxHeight > 0 {
		bestLabel = fmt.Sprintf("Máxima calidad (%dp)", maxHeight)
	}

	opts := []DownloadOption{
		{
			ID:          PresetBestVideo,
			Label:       bestLabel,
			Description: "Video MP4 con el mejor audio disponible",
			Kind:        "video",
			Ext:         "mp4",
			Default:     true,
		},
	}

	if maxHeight == 0 || maxHeight >= 1080 {
		opts = append(opts, DownloadOption{
			ID:          Preset1080p,
			Label:       "1080p Full HD",
			Description: "Equilibrio ideal de nitidez y peso",
			Kind:        "video",
			Ext:         "mp4",
		})
	}
	if maxHeight == 0 || maxHeight >= 720 {
		opts = append(opts, DownloadOption{
			ID:          Preset720p,
			Label:       "720p HD",
			Description: "Ligero para compartir rápido",
			Kind:        "video",
			Ext:         "mp4",
		})
	}
	opts = append(opts,
		DownloadOption{
			ID:          Preset480p,
			Label:       "480p SD",
			Description: "Máximo ahorro de espacio",
			Kind:        "video",
			Ext:         "mp4",
		},
		DownloadOption{
			ID:          PresetMP3_320,
			Label:       "MP3 · 320 kbps",
			Description: "Audio de alta fidelidad",
			Kind:        "audio",
			Ext:         "mp3",
		},
		DownloadOption{
			ID:          PresetMP3_192,
			Label:       "MP3 · 192 kbps",
			Description: "Audio estándar ligero",
			Kind:        "audio",
			Ext:         "mp3",
		},
		DownloadOption{
			ID:          PresetM4A,
			Label:       "M4A · AAC",
			Description: "Audio original sin recodificar cuando es posible",
			Kind:        "audio",
			Ext:         "m4a",
		},
	)

	if hasThumbnail {
		opts = append(opts, DownloadOption{
			ID:          PresetThumbnail,
			Label:       "Portada / Miniatura",
			Description: "Imagen en máxima resolución",
			Kind:        "image",
			Ext:         "jpg",
		})
	}

	return opts
}

// JSRuntimeArgs returns yt-dlp flags to enable an available JavaScript runtime (deno or node)
// so YouTube signature/n-challenge extraction succeeds without 403 errors.
func JSRuntimeArgs() []string {
	if p, err := exec.LookPath("deno"); err == nil {
		return []string{"--js-runtimes", "deno:" + p}
	}
	if p, err := exec.LookPath("node"); err == nil {
		return []string{"--js-runtimes", "node:" + p}
	}
	return nil
}

// FetchInfo queries yt-dlp for metadata without downloading the media.
func FetchInfo(ctx context.Context, mediaURL string, platform Platform, cookiesPath string) (*Info, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	args := []string{
		"--dump-single-json",
		"--no-playlist",
		"--no-warnings",
		"--skip-download",
	}
	args = append(args, JSRuntimeArgs()...)
	if cookiesPath != "" {
		args = append(args, "--cookies", cookiesPath)
	}
	args = append(args, mediaURL)

	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return nil, fmt.Errorf("no se pudo leer el enlace: %s", errMsg)
	}

	var raw ytdlpRawInfo
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		return nil, fmt.Errorf("error procesando metadatos: %w", err)
	}

	author := strings.TrimSpace(raw.Uploader)
	if author == "" {
		author = strings.TrimSpace(raw.Channel)
	}
	if author == "" {
		author = string(platform)
	}

	maxHeight := 0
	for _, f := range raw.Formats {
		if f.VCodec != "" && f.VCodec != "none" && f.Height > maxHeight {
			maxHeight = f.Height
		}
	}

	title := strings.TrimSpace(raw.Title)
	if title == "" {
		title = "Contenido sin título"
	}

	return &Info{
		URL:       mediaURL,
		Platform:  platform,
		Title:     title,
		Author:    author,
		Duration:  raw.Duration,
		Thumbnail: raw.Thumbnail,
		Options:   DefaultOptions(maxHeight, raw.Thumbnail != ""),
	}, nil
}

// CheckBinary verifies whether a required CLI binary is available on PATH.
func CheckBinary(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
