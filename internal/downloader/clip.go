package downloader

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
)

func (dl *Downloader) ClipSourceURL(ctx context.Context, slug string, quality unit.QualityKind) (string, error) {
	clip, err := dl.gql.ClipMetadata(ctx, slug)
	if err != nil {
		return "", err
	}
	at := clip.PlaybackAccessToken
	clipSrc := unit.DiscoverQuality(clip.Assets[0].VideoQualities, quality.String())
	full := fmt.Sprintf("%s?sig=%s&token=%s", clipSrc, url.QueryEscape(at.Signature), url.QueryEscape(at.Value))
	return full, nil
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
