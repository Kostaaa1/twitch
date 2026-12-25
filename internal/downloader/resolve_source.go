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
		clipSrc, err := dl.ClipSourceURL(ctx, u.Target.ClipSlug, u.Quality)
		if err != nil {
			return nil, err
		}
		src.ClipSourceURL = clipSrc

	case unit.KindLivestream:
		if u.Target.MediaPlaylist == "" {
			channel := u.Target.ChannelName

			if u.Target.MasterPlaylist == "" {
				var err error
				u.Target.MasterPlaylist, err = dl.usher.StreamMasterURL(ctx, channel)
				if err != nil {
					return nil, err
				}
			}

			master, err := dl.usher.StreamMasterPlaylist(ctx, channel, u.Target.MasterPlaylist)
			if err != nil {
				return nil, err
			}

			variant, err := master.VariantPlaylistByQuality(u.Quality)
			if err != nil {
				return nil, err
			}

			u.Target.MediaPlaylist = variant.SourceURL
			u.SelectedQuality = variant.StableVariantID

			dl.unitLogger(u).Info(
				"variant selected",
				"requested", u.Quality.String(),
				"selected", variant.StableVariantID,
				"resolution", variant.Resolution,
				"codecs", variant.Codecs,
			)
		}

		media, err := dl.fetchMediaPlaylist(ctx, u.Target.MediaPlaylist)
		if err != nil {
			return nil, err
		}
		src.StreamMediaList = media
	case unit.KindVOD:
		vodID := u.Target.VodID
		if u.Target.MediaPlaylist == "" {
			if u.Target.MasterPlaylist == "" {
				masterURL, err := dl.usher.VideoMasterURL(ctx, vodID)
				if err != nil {
					return nil, err
				}
				u.Target.MasterPlaylist = masterURL
			}

			master, err := dl.usher.MasterPlaylistVideo(ctx, vodID, u.Target.MasterPlaylist)
			if err != nil {
				return nil, err
			}

			variant, err := master.VariantPlaylistByQuality(u.Quality)
			if err != nil {
				return nil, err
			}

			u.Target.MediaPlaylist = variant.SourceURL
			u.SelectedQuality = variant.StableVariantID

			dl.unitLogger(u).Info(
				"variant selected",
				"requested", u.Quality.String(),
				"selected", variant.StableVariantID,
				"resolution", variant.Resolution,
				"codecs", variant.Codecs,
			)
		}

		media, err := dl.fetchMediaPlaylist(ctx, u.Target.MediaPlaylist)
		if err != nil {
			return nil, err
		}
		src.VideoMediaList = media
	}

	return src, nil
}
