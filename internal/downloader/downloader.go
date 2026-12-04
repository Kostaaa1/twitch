package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/internal/httputil"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
	"github.com/Kostaaa1/twitch/pkg/twitch/usher"
)

type Transfer struct {
	// max number of segments that can be fetched ahead accross all unit.Unit.unit.Units
	// if specified it will be used instead of MaxReadAheadPerunit.Unit
	MaxReadAheadGlobal int
	// max number of segments that can be fetched ahead per unit.Unit (prevent unlimited ahead fetching)
	MaxReadAheadPerUnit int
	// each unit.Unit spawns N amount of workers that fetches the segments
	MaxWorkersPerUnit int
	// if twitch rate limits us
	MaxRetries       int
	ExpBackoffPeriod int
}

func defaultTransfer() *Transfer {
	return &Transfer{
		MaxReadAheadPerUnit: 32,
		MaxWorkersPerUnit:   4,
		MaxReadAheadGlobal:  0,
	}
}

type Downloader struct {
	gql          *gql.Client
	http         *http.Client
	usher        *usher.Client
	retryMuteSeg bool
	transfer     *Transfer
	templates    *FilenameTemplate
}

type downloaderOptFn func(dl *Downloader)

func WithFilenameTemplates(t *FilenameTemplate) downloaderOptFn {
	return func(dl *Downloader) {
		dl.templates = t
	}
}

func WithTransfer(t *Transfer) downloaderOptFn {
	return func(dl *Downloader) {
		dl.transfer = t
	}
}

func New(gql *gql.Client, http *http.Client, opts ...downloaderOptFn) *Downloader {
	dl := &Downloader{
		usher:        usher.New(http, gql),
		gql:          gql,
		http:         http,
		retryMuteSeg: true,
		transfer:     defaultTransfer(),
		templates:    DefaultFilenameTemplates(),
	}
	for _, opt := range opts {
		opt(dl)
	}
	return dl
}

type MediaSource struct {
	ClipSourceURL     string
	StreamVariantList *m3u8.VariantPlaylist
	VideoVariantList  *m3u8.VariantPlaylist
}

func (dl *Downloader) ResolveMediaSource(ctx context.Context, u *unit.Unit) (*MediaSource, error) {
	src := new(MediaSource)

	switch u.Type {
	case unit.KindClip:
		clipSrc, err := dl.ClipSourceURL(ctx, u.ID, u.Quality)
		if err != nil {
			return nil, err
		}
		src.ClipSourceURL = clipSrc
	case unit.KindLivestream:
		list, err := dl.streamVariantPlaylist(ctx, u.ID, u.Quality)
		if err != nil {
			return nil, err
		}
		src.StreamVariantList = list
	case unit.KindVOD:
		variant, err := dl.videoVariantPlaylist(ctx, u.ID, u.Quality)
		if err != nil {
			return nil, err
		}
		src.VideoVariantList = variant
	}

	return src, nil
}

// TODO: closing files
func (dl *Downloader) Download(ctx context.Context, u *unit.Unit) error {
	if u.Error != nil {
		return u.Error
	}
	defer func() {
		u.NotifyDone()
	}()

	// TODO: avoid calling if filename is provided or Writer is set (we do not need to create file)
	info, err := dl.gql.MediaInfo(ctx, u.ID, gql.MediaKind(u.Type.String()))
	if err != nil {
		u.Error = fmt.Errorf("failed to fetch media info needed for filenme: %v", err)
		return err
	}
	u.SetMediaInfo(info)

	filename, err := dl.ParseFilenameTemplate(u)
	if err != nil {
		return err
	}
	u.SetFilename(filename)

	src, err := dl.ResolveMediaSource(ctx, u)
	if err != nil {
		u.Error = err
		return err
	}

	switch u.Type {
	case unit.KindVOD:
		u.Error = dl.downloadVideo(ctx, u, src.VideoVariantList)
	case unit.KindClip:
		u.Error = dl.downloadClip(ctx, u, src.ClipSourceURL)
	case unit.KindLivestream:
		u.Error = dl.recordLivestream(ctx, u, src.StreamVariantList)
	}

	return u.Error
}

func (dl *Downloader) fetchCopySeg(ctx context.Context, u *unit.Unit, segURL string) error {
	r, err := dl.fetchSegment(ctx, u, segURL)
	if err != nil {
		return err
	}
	defer r.Close()

	if _, err := u.Copy(r); err != nil {
		return err
	}

	return nil
}

func (dl *Downloader) fetchSegment(ctx context.Context, u *unit.Unit, segURL string) (io.ReadCloser, error) {
	if err := u.EnforceWriter(segURL); err != nil {
		return nil, err
	}

	candidates, recovering := u.Candidates(segURL)

	for i, candidate := range candidates {
		resp, err := httputil.Do(ctx, dl.http, candidate, http.MethodGet, nil, nil)
		if err != nil {
			return nil, err
		}

		code := resp.StatusCode

		if code < 200 || code >= 300 {
			if code == http.StatusForbidden {
				resp.Body.Close()
				continue
			}
			b, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				return nil, fmt.Errorf("failed to read the error response: %v", err)
			}
			return nil, fmt.Errorf("failed to fetch segment - invalid status code %d: response: %s", code, string(b))
		}

		if recovering {
			if i == len(candidates)-1 {
				u.UnmuteFailStreak.Add(1)
			} else {
				u.UnmuteFailStreak.Store(0)
			}
		}

		return resp.Body, nil
	}

	return nil, fmt.Errorf("failed to fetch the segment: url=%s", segURL)
}
