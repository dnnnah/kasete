package media

import "testing"

func TestValidateMediaURL(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantPlatform Platform
		wantErr      error
	}{
		{
			name:         "youtube watch",
			input:        "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			wantPlatform: PlatformYouTube,
		},
		{
			name:         "youtube short link",
			input:        "https://youtu.be/dQw4w9WgXcQ",
			wantPlatform: PlatformYouTube,
		},
		{
			name:         "tiktok mobile short link",
			input:        "https://vm.tiktok.com/ZM123456/",
			wantPlatform: PlatformTikTok,
		},
		{
			name:         "instagram reel",
			input:        "https://www.instagram.com/reel/C123456789/",
			wantPlatform: PlatformInstagram,
		},
		{
			name:         "x status",
			input:        "https://x.com/user/status/1234567890",
			wantPlatform: PlatformX,
		},
		{
			name:         "twitter status",
			input:        "https://twitter.com/user/status/1234567890",
			wantPlatform: PlatformX,
		},
		{
			name:    "unsupported host",
			input:   "https://example.com/video.mp4",
			wantErr: ErrUnsupportedPlatform,
		},
		{
			name:    "ssrf localhost",
			input:   "http://127.0.0.1:8080/api/health",
			wantErr: ErrUnsupportedPlatform,
		},
		{
			name:    "non-http scheme",
			input:   "file:///etc/passwd",
			wantErr: ErrInvalidURL,
		},
		{
			name:    "empty",
			input:   "   ",
			wantErr: ErrInvalidURL,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotURL, gotPlatform, err := ValidateMediaURL(tc.input)
			if tc.wantErr != nil {
				if err != tc.wantErr {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotPlatform != tc.wantPlatform {
				t.Fatalf("expected platform %s, got %s", tc.wantPlatform, gotPlatform)
			}
			if gotURL == "" {
				t.Fatalf("expected normalized URL, got empty string")
			}
		})
	}
}

func BenchmarkValidateMediaURL(b *testing.B) {
	urls := []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://vm.tiktok.com/ZM123456/",
		"https://www.instagram.com/reel/C123456789/",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = ValidateMediaURL(urls[i%len(urls)])
	}
}
