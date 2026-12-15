package downloader

import (
	"context"
	"fmt"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
)

type mediaSource struct {
	ClipSourceURL   string
	StreamMediaList *m3u8.MediaPlaylist
	VideoMediaList  *m3u8.MediaPlaylist
}

func (dl *Downloader) resolveMediaSource(ctx context.Context, u *unit.Unit) (*mediaSource, error) {
	src := new(mediaSource)

	switch u.Kind {
	case unit.KindClip:
		clipSrc, err := dl.ClipSourceURL(ctx, u.Target, u.Quality)
		if err != nil {
			return nil, err
		}
		fmt.Println("clip source", clipSrc)
		src.ClipSourceURL = clipSrc
	case unit.KindLivestream:
		if u.MediaPlaylistURL == "" {
			masterURL := u.MasterPlaylistURL
			if u.MasterPlaylistURL == "" {
				var err error
				masterURL, err = dl.usher.StreamMasterURL(ctx, u.Target)
				if err != nil {
					return nil, err
				}
			}
			master, err := dl.usher.StreamMasterPlaylist(ctx, u.Target, masterURL)
			if err != nil {
				return nil, err
			}
			fmt.Println("master", master.Serialized)

			variant, err := master.VariantPlaylistByQuality(u.Quality)
			if err != nil {
				return nil, err
			}

			u.MediaPlaylistURL = variant.SourceURL
			u.SelectedQuality = variant.StableVariantID

			dl.unitLogger(u).Info(
				"variant selected",
				"requested", u.Quality.String(),
				"selected", variant.StableVariantID,
				"resolution", variant.Resolution,
				"codecs", variant.Codecs,
			)
		}

		media, err := dl.fetchMediaPlaylist(ctx, u.MediaPlaylistURL)
		if err != nil {
			return nil, err
		}
		src.StreamMediaList = media
	case unit.KindVOD:
		if u.MediaPlaylistURL == "" {
			if u.MasterPlaylistURL == "" {
				masterURL, err := dl.usher.VideoMasterURL(ctx, u.Target)
				if err != nil {
					return nil, err
				}
				u.MasterPlaylistURL = masterURL
			}

			master, err := dl.usher.MasterPlaylistVideo(ctx, u.Target, u.MasterPlaylistURL)
			if err != nil {
				return nil, err
			}

			variant, err := master.VariantPlaylistByQuality(u.Quality)
			if err != nil {
				return nil, err
			}
			u.MediaPlaylistURL = variant.SourceURL
			u.SelectedQuality = variant.StableVariantID

			dl.unitLogger(u).Info(
				"variant selected",
				"requested", u.Quality.String(),
				"selected", variant.StableVariantID,
				"resolution", variant.Resolution,
				"codecs", variant.Codecs,
			)
		}

		media, err := dl.fetchMediaPlaylist(ctx, u.MediaPlaylistURL)
		if err != nil {
			return nil, err
		}
		src.VideoMediaList = media
	}

	return src, nil
}

// 1440 clip
// https://d1ndex63qxojbr.cloudfront.net/nauth/46bf26da-9575-4c84-ac9c-ce1c2d24b62e/landscape/hevc/1440/index.mp4?token=%7B%22authorization%22%3A%7B%22forbidden%22%3Afalse%2C%22reason%22%3A%22%22%7D%2C%22clip_slug%22%3A%22CoyExquisiteSpiderPanicBasket-QMNMK6z6HSSbgtw2%22%2C%22device_id%22%3A%2247d8406c32a84114bf885015f55d303e%22%2C%22expires%22%3A1797415775%2C%22user_id%22%3A%22972597583%22%2C%22version%22%3A3%7D&sig=87c9f5e0a7d8425d70cf4e0445f26e030d6af051
