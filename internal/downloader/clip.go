package downloader

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
)

func discoverQuality(videoQualities []gql.VideoQuality, target unit.QualityKind) (string, error) {
	if target == unit.QualityAudioOnly {
		for i := len(videoQualities) - 1; i >= 0; i-- {
			vq := videoQualities[i]
			if vq.StableVariantID == "audio_only" {
				return vq, nil
			}
		}
		return "", fmt.Errorf("audio playlist not found for clip: %s", "todo: add clip slug")
	}

	var lastURL string
	for _, vq := range videoQualities {
		if vq.Height == 0 {
			continue
		}
		if vq.Height <= target.Height() {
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
	clipSrc, err := discoverQuality(clip.Assets[0].VideoQualities, quality.String())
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
