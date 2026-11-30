package downloader

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
)

func (dl *Downloader) downloadClip(ctx context.Context, u *unit.Unit) error {
	clip, err := dl.gql.ClipMetadata(ctx, u.ID)
	if err != nil {
		return err
	}
	at := clip.PlaybackAccessToken

	clipSrc := unit.DiscoverQuality(clip.Assets[0].VideoQualities, u.Quality.String())
	signedURL := fmt.Sprintf("%s?sig=%s&token=%s", clipSrc, url.QueryEscape(at.Signature), url.QueryEscape(at.Value))

	u.SetExtFromURL(signedURL)

	if u.Quality == unit.QualityAudioOnly {
		// n, err = extractAudio(usherURL, unit.Writer)
		return errors.New("audio quality for clip not supported yet")
	} else {
		if err := dl.fetchCopy(ctx, u, signedURL); err != nil {
			return err
		}
	}

	return nil
}
