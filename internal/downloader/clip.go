package downloader

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
)

func discoverQuality(qualities []gql.DownloadQuality, target unit.QualityKind) (string, error) {
	if target == unit.QualityAudioOnly {
		return "", fmt.Errorf("clips audio only is currently not supported")
	}

	var lastURL string
	for _, vq := range qualities {
		h, err := strconv.Atoi(vq.Quality)
		if err != nil {
			return "", err
		}
		if h == 0 {
			continue
		}
		if h <= target.Height() {
			return vq.SourceURL, nil
		}
		lastURL = vq.SourceURL
	}

	if lastURL == "" {
		return "", fmt.Errorf("error: quality not found for clip: %s", target)
	}

	return lastURL, nil
}

func (dl *Downloader) ClipSourceURL(ctx context.Context, slug string, quality unit.QualityKind) (string, error) {
	clip, err := dl.gql.ShareClipRenderStatus(ctx, slug)
	if err != nil {
		return "", err
	}
	at := clip.PlaybackAccessToken
	clipSrc, err := discoverQuality(clip.Assets[0].DownloadQualities, quality)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s?sig=%s&token=%s", clipSrc, url.QueryEscape(at.Signature), url.QueryEscape(at.Value)), nil
}

func (dl *Downloader) downloadClip(ctx context.Context, u *unit.Unit, srcURL string) error {
	if u.Quality == unit.QualityAudioOnly {
		return errors.New("audio quality for clip not supported yet")
	} else {
		if err := dl.fetchCopySeg(ctx, u, srcURL); err != nil {
			return err
		}
	}
	return nil
}
