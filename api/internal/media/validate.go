package media

import (
	"errors"
	"net/url"
	"strings"
)

// Platform identifies a supported media source.
type Platform string

const (
	PlatformYouTube   Platform = "youtube"
	PlatformTikTok    Platform = "tiktok"
	PlatformInstagram Platform = "instagram"
	PlatformX         Platform = "x"
)

var (
	ErrInvalidURL          = errors.New("URL inválida")
	ErrUnsupportedPlatform = errors.New("solo se admiten enlaces de YouTube, TikTok, Instagram y X")
)

var allowedHosts = map[string]Platform{
	"youtube.com":       PlatformYouTube,
	"www.youtube.com":   PlatformYouTube,
	"m.youtube.com":     PlatformYouTube,
	"music.youtube.com": PlatformYouTube,
	"youtu.be":          PlatformYouTube,
	"tiktok.com":        PlatformTikTok,
	"www.tiktok.com":    PlatformTikTok,
	"m.tiktok.com":      PlatformTikTok,
	"vm.tiktok.com":     PlatformTikTok,
	"vt.tiktok.com":     PlatformTikTok,
	"instagram.com":     PlatformInstagram,
	"www.instagram.com": PlatformInstagram,
	"m.instagram.com":   PlatformInstagram,
	"ddinstagram.com":   PlatformInstagram,
	"x.com":             PlatformX,
	"www.x.com":         PlatformX,
	"mobile.x.com":      PlatformX,
	"twitter.com":       PlatformX,
	"www.twitter.com":   PlatformX,
	"mobile.twitter.com": PlatformX,
	"fxtwitter.com":     PlatformX,
	"vxtwitter.com":     PlatformX,
}

// ValidateMediaURL checks that rawURL is an HTTP(S) URL for a supported platform
// and returns the normalized URL string and detected platform.
func ValidateMediaURL(rawURL string) (string, Platform, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || len(trimmed) > 2048 {
		return "", "", ErrInvalidURL
	}
	if strings.ContainsAny(trimmed, "\r\n\t ") {
		return "", "", ErrInvalidURL
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return "", "", ErrInvalidURL
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", "", ErrInvalidURL
	}

	host := strings.ToLower(parsed.Hostname())
	platform, ok := allowedHosts[host]
	if !ok {
		return "", "", ErrUnsupportedPlatform
	}

	return parsed.String(), platform, nil
}
