package media

import "testing"

func TestDefaultOptionsHighestIsDefault(t *testing.T) {
	opts := DefaultOptions(2160, true)
	if len(opts) == 0 {
		t.Fatalf("expected non-empty options")
	}
	if !opts[0].Default || opts[0].ID != PresetBestVideo {
		t.Fatalf("expected first option to be default best video, got %+v", opts[0])
	}

	hasThumb := false
	for _, opt := range opts {
		if opt.ID == PresetThumbnail {
			hasThumb = true
		}
	}
	if !hasThumb {
		t.Fatalf("expected thumbnail option when hasThumbnail=true")
	}
}

func TestDefaultOptionsWithoutThumbnailAndLowRes(t *testing.T) {
	opts := DefaultOptions(720, false)
	for _, opt := range opts {
		if opt.ID == Preset1080p {
			t.Fatalf("did not expect 1080p option for 720p source")
		}
		if opt.ID == PresetThumbnail {
			t.Fatalf("did not expect thumbnail option when hasThumbnail=false")
		}
	}
}
