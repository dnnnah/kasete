package export

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dnnnah/kasete/api/internal/store"
)

// ToMarkdown renders a media item, optional AI summary, and timestamped segments as Markdown.
func ToMarkdown(item store.MediaItem, segments []store.Segment) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", item.Title)
	fmt.Fprintf(&b, "- **Fuente:** `%s`\n", item.Source)
	if item.Language != "" {
		fmt.Fprintf(&b, "- **Idioma:** `%s`\n", item.Language)
	}
	b.WriteString("\n")

	if strings.TrimSpace(item.SummaryJSON) != "" {
		var summary map[string]any
		if err := json.Unmarshal([]byte(item.SummaryJSON), &summary); err == nil {
			if execSum, ok := summary["executive_summary"].(string); ok && execSum != "" {
				b.WriteString("## Resumen Ejecutivo\n\n")
				b.WriteString(execSum + "\n\n")
			}
		}
	}

	b.WriteString("## Transcripción\n\n")
	for _, seg := range segments {
		fmt.Fprintf(&b, "- **[%s]** %s\n", formatClock(seg.StartSec), seg.Text)
	}
	return b.String()
}

// ToSRT renders transcript segments in SubRip (.srt) format.
func ToSRT(segments []store.Segment) string {
	var b strings.Builder
	for i, seg := range segments {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n",
			i+1,
			formatTimestamp(seg.StartSec, ","),
			formatTimestamp(seg.EndSec, ","),
			seg.Text,
		)
	}
	return b.String()
}

// ToVTT renders transcript segments in WebVTT (.vtt) format.
func ToVTT(segments []store.Segment) string {
	var b strings.Builder
	b.WriteString("WEBVTT\n\n")
	for _, seg := range segments {
		fmt.Fprintf(&b, "%s --> %s\n%s\n\n",
			formatTimestamp(seg.StartSec, "."),
			formatTimestamp(seg.EndSec, "."),
			seg.Text,
		)
	}
	return b.String()
}

// ToJSON renders the media item, optional summary, and segments as structured JSON.
func ToJSON(item store.MediaItem, segments []store.Segment) ([]byte, error) {
	payload := map[string]any{
		"media":    item,
		"segments": segments,
	}
	if strings.TrimSpace(item.SummaryJSON) != "" {
		var summary any
		if err := json.Unmarshal([]byte(item.SummaryJSON), &summary); err == nil {
			payload["summary"] = summary
		}
	}
	return json.MarshalIndent(payload, "", "  ")
}

func formatClock(sec float64) string {
	total := int(sec)
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

func formatTimestamp(sec float64, sep string) string {
	if sec < 0 {
		sec = 0
	}
	totalMs := int(sec * 1000)
	ms := totalMs % 1000
	totalSec := totalMs / 1000
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	return fmt.Sprintf("%02d:%02d:%02d%s%03d", h, m, s, sep, ms)
}
