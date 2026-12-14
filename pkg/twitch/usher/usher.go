package usher

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/Kostaaa1/twitch/internal/httputil"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
)

// TODO: use qualityies from unit/quality_kind.go
var qualityFormats = map[string]struct {
	Format string
	Res    string
	FPS    string
}{
	"chunked": {Format: "1440p60", Res: "2560x1440", FPS: "60"},
	"1440p60": {Format: "1440p60", Res: "2560x1440", FPS: "60"},
	// "chunked":    {Format: "1080p60", Res: "1920x1080", FPS: "60"},
	"1080p60":    {Format: "1080p60", Res: "1920x1080", FPS: "60"},
	"1080p30":    {Format: "1080p30", Res: "1920x1080", FPS: "30"},
	"720p60":     {Format: "720p60", Res: "1280x720", FPS: "60"},
	"720p30":     {Format: "720p30", Res: "1280x720", FPS: "30"},
	"480p30":     {Format: "480p30", Res: "854x480", FPS: "30"},
	"360p30":     {Format: "360p30", Res: "640x360", FPS: "30"},
	"160p30":     {Format: "160p30", Res: "284x160", FPS: "30"},
	"audio_only": {Format: "audio_only", Res: "audio_only", FPS: ""},
}

type Client struct {
	http *http.Client
	gql  *gql.Client
}

func New(http *http.Client, gql *gql.Client) *Client {
	return &Client{http, gql}
}

func (c *Client) StreamMasterURL(ctx context.Context, channel string) (string, error) {
	tok, err := c.gql.StreamPlaybackAccessToken(ctx, channel)
	if err != nil {
		return "", fmt.Errorf("failed to get livestream credentials: %w", err)
	}
	return fmt.Sprintf(
		"https://usher.ttvnw.net/api/channel/hls/%s.m3u8?token=%s&sig=%s&allow_audio_only=true&allow_source=true",
		channel,
		tok.Value,
		tok.Signature,
	), nil
}

func (c *Client) StreamMasterPlaylist(ctx context.Context, channel string, masterURL string) (*m3u8.MasterPlaylist, error) {
	b, code, err := httputil.DoBytes(ctx, c.http, masterURL, http.MethodGet, nil, nil)
	if err != nil {
		return nil, err
	}
	if code == http.StatusNotFound {
		return nil, fmt.Errorf("channel %s is not currently live", channel)
	}
	if code < http.StatusOK || code >= http.StatusMultipleChoices {
		return nil, errors.New("master m3u8: got invalid status when fetched")
	}
	master := m3u8.Master(b)
	master.Source = masterURL
	return master, nil
}

func (c *Client) VideoMasterURL(ctx context.Context, vodID string) (string, error) {
	tok, err := c.gql.VideoPlaybackAccessToken(ctx, vodID)
	if err != nil {
		return "", err
	}
	// TODO: investigate params
	return fmt.Sprintf(
		"https://usher.ttvnw.net/vod/%s?nauth=%s&nauthsig=%s&allow_audio_only=true&allow_source=true",
		vodID,
		tok.Value,
		tok.Signature,
	), nil
}

func (c *Client) MasterPlaylistVideo(ctx context.Context, vodID string, masterURL string) (*m3u8.MasterPlaylist, error) {
	b, code, err := httputil.DoBytes(ctx, c.http, masterURL, http.MethodGet, nil, nil)
	if code == http.StatusForbidden {
		return c.mockMasterPlaylist(ctx, vodID)
	}
	if err != nil {
		return nil, err
	}
	return m3u8.Master(b), nil
}

func parsePreviewURL(previewURL string) (string, string, error) {
	u, err := url.Parse(previewURL)
	if err != nil {
		return "", "", err
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 1 {
		return "", "", errors.New("")
	}
	subdomain := strings.Split(u.Hostname(), ".")[0]
	id := parts[0]
	return subdomain, id, nil
}

func (c *Client) mockMasterPlaylist(ctx context.Context, vodID string) (*m3u8.MasterPlaylist, error) {
	bt, previewURL, err := c.gql.SeekPreviewsURL(ctx, vodID)
	if err != nil {
		return nil, err
	}

	if previewURL == "" {
		return nil, fmt.Errorf("failed to acquire previewURL for video: %s", vodID)
	}

	subdomain, id, err := parsePreviewURL(previewURL)
	if err != nil {
		return nil, err
	}

	master := m3u8.MasterPlaylist{
		Origin:          "s3",
		B:               false,
		Region:          "EU",
		UserIP:          "127.0.0.1",
		Cluster:         "cloudfront_vod",
		UserCountry:     "BE",
		ManifestCluster: "cloudfront_vod",
	}

	for key, value := range qualityFormats {
		var listURL string

		switch bt {
		case "UPLOAD":
		case "HIGHLIGHT":
		case "ARCHIVE":
			listURL = fmt.Sprintf("https://%s.cloudfront.net/%s/%s/index-dvr.m3u8", subdomain, id, key)
		default:
			return nil, errors.New("unsupported broadcast type")
		}

		if listURL == "" {
			return nil, errors.New("failed to create mock master playlist: missing list url")
		}

		resp, err := c.http.Head(listURL)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			vp := &m3u8.VariantPlaylist{
				Source:     listURL,
				Bandwidth:  "", // ????
				Codecs:     "avc1.64002A,mp4a.40.2",
				Video:      value.Format,
				Resolution: value.Res,
				FrameRate:  value.FPS,
			}
			master.Lists = append(master.Lists, vp)
		}
	}

	return &master, nil
}
