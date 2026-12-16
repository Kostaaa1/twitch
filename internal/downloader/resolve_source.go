package downloader

import (
	"context"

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
