package jobs

import (
	"testing"

	"github.com/dnnnah/kasete/api/internal/media"
)

func TestParseProgressLine(t *testing.T) {
	pct, speed, eta, ok := parseProgressLine("kasete: 42.5%|3.12MiB/s|00:08")
	if !ok {
		t.Fatalf("expected progress line to parse")
	}
	if pct != 42.5 || speed != "3.12MiB/s" || eta != "00:08" {
		t.Fatalf("unexpected values: pct=%v speed=%q eta=%q", pct, speed, eta)
	}

	if _, _, _, ok := parseProgressLine("[Merger] Merging formats"); ok {
		t.Fatalf("did not expect non-progress line to match")
	}
}

func TestBuildYTDLPArgsPresets(t *testing.T) {
	presets := []media.PresetID{
		media.PresetBestVideo,
		media.Preset1080p,
		media.Preset720p,
		media.Preset480p,
		media.PresetMP3_320,
		media.PresetMP3_192,
		media.PresetM4A,
		media.PresetThumbnail,
	}

	for _, preset := range presets {
		args := buildYTDLPArgs("https://youtu.be/dQw4w9WgXcQ", preset, "/tmp/job1", "")
		if len(args) < 5 {
			t.Fatalf("expected args for preset %s", preset)
		}
		if args[len(args)-1] != "https://youtu.be/dQw4w9WgXcQ" {
			t.Fatalf("expected URL as final arg for preset %s", preset)
		}
	}
}

func BenchmarkParseProgressLine(b *testing.B) {
	line := "kasete: 42.5%|3.12MiB/s|00:08"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _, _ = parseProgressLine(line)
	}
}

func BenchmarkBuildYTDLPArgs(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = buildYTDLPArgs("https://youtu.be/dQw4w9WgXcQ", media.PresetBestVideo, "/tmp/job1", "")
	}
}
