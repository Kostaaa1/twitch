package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/internal/fileutil"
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
	gql               *gql.Client
	http              *http.Client
	usher             *usher.Client
	retryMuteSeg      bool
	disabledOverwrite bool
	transfer          *Transfer
	templates         *FilenameTemplate
	notifyFn          func(Progress)
}

func (u *Downloader) SetProgressNotifier(fn func(Progress)) {
	u.notifyFn = fn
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
	ClipSourceURL   string
	StreamMediaList *m3u8.MediaPlaylist
	VideoMediaList  *m3u8.MediaPlaylist
}

func (dl *Downloader) ResolveMediaSource(ctx context.Context, u *unit.Unit) (*MediaSource, error) {
	src := new(MediaSource)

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
			variant, err := master.VariantPlaylistByQuality(u.Quality.String())
			if err != nil {
				return nil, err
			}
			u.MediaPlaylistURL = variant.Source
		}

		if u.MediaPlaylistURL == "" {
			panic("should not happen")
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
			variant, err := master.VariantPlaylistByQuality(u.Quality.String())
			if err != nil {
				return nil, err
			}
			u.MediaPlaylistURL = variant.Source
		}

		media, err := dl.fetchMediaPlaylist(ctx, u.MediaPlaylistURL)
		if err != nil {
			return nil, err
		}
		src.VideoMediaList = media
	}

	return src, nil
}

func (dl *Downloader) unitFilenameFromTemplate(ctx context.Context, u *unit.Unit) (string, error) {
	info, err := dl.gql.MediaInfo(ctx, u.Target, gql.MediaKind(u.Kind.String()))
	if err != nil {
		return "", fmt.Errorf("failed to fetch media info needed for filename: %v", err)
	}
	return dl.ParseFilenameTemplate(u, info)
}

func extFromURL(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil {
		return path.Ext(u.Path)
	}
	if i := strings.IndexAny(rawURL, "?#"); i != -1 {
		rawURL = rawURL[:i]
	}
	return path.Ext(rawURL)
}

func unitFileExt(u *unit.Unit, src *MediaSource) (string, error) {
	switch u.Kind {
	case unit.KindClip:
		return ".mp4", nil
	case unit.KindVOD:
		if len(src.VideoMediaList.Segments) < 1 {
			return "", fmt.Errorf("video media playlist doesn't have segments")
		}
		seg := src.VideoMediaList.Segments[0]
		return extFromURL(seg.URI), nil
	case unit.KindLivestream:
		if len(src.StreamMediaList.Segments) < 1 {
			return "", fmt.Errorf("stream media playlist doesn't have segments")
		}
		seg := src.StreamMediaList.Segments[0]
		return extFromURL(seg.URI), nil
	default:
		panic("invalid unit quality")
	}
}

// TODO: add resumable files
// 1. add extension .part initially
// 2. create .json file per unit which will hold metadata that will allow us to resume from previous segment
// 2. write to it, on every copy/write, update json first, then write to the .part file
// 3. when done: delete json -> rename file (strip .part) and thats it.
// When to do FSYNC? since we open file and can write stream for 48 hours straight, does this mean that we can run out of RAM?
// fsync is needed to dump the actuall data to the disk, does Write and Copy run fsync?
func (dl *Downloader) openFile(ctx context.Context, u *unit.Unit, src *MediaSource) (*os.File, error) {
	ext, err := unitFileExt(u, src)
	if err != nil {
		return nil, err
	}

	filename, err := dl.unitFilenameFromTemplate(ctx, u)
	if err != nil {
		return nil, err
	}

	path := filepath.Join(u.Dir(), filename+ext)
	dir, filename := filepath.Split(path)
	filename = fileutil.SanitizeFilename(filename)
	path = filepath.Join(dir, filename)

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}

	flags := os.O_WRONLY
	flags |= os.O_CREATE
	flags |= os.O_EXCL
	// if dl.disabledOverwrite {
	// }

	f, err := os.OpenFile(path, flags, 0644)
	if errors.Is(err, fs.ErrExist) {
		return nil, fmt.Errorf("file already exists: %s", path)
	}

	return f, err
}

func (dl *Downloader) fetchMediaPlaylist(ctx context.Context, src string) (*m3u8.MediaPlaylist, error) {
	resp, err := httputil.Do(ctx, dl.http, src, http.MethodGet, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	code := resp.StatusCode
	if code < 200 || code >= 300 {
		if code == http.StatusNotFound {
			return nil, fmt.Errorf("failed to fetch media playlist: not found: source=%s", src)
		}
		return nil, fmt.Errorf("failed to fetch media playlist: non-success code: source=%s code=%d", src, code)
	}

	return m3u8.ParseMediaPlaylist(resp.Body, src)
}

func (dl *Downloader) fetchCopySeg(ctx context.Context, u *unit.Unit, segURL string) error {
	r, err := dl.fetchSegment(ctx, u, segURL)
	if err != nil {
		return err
	}
	defer r.Close()

	n, err := io.Copy(u.Writer(), r)
	if err != nil {
		return err
	}
	dl.notifyProgress(u, n)

	return nil
}

func (dl *Downloader) fetchSegment(ctx context.Context, u *unit.Unit, segURL string) (io.ReadCloser, error) {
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
				return nil, fmt.Errorf("failed to read the body for invalid status code: url=%s error=%v", candidate, err)
			}

			return nil, fmt.Errorf("failed to fetch segment - invalid status: url=%s code=%d response=%s", candidate, code, string(b))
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

func (dl *Downloader) Download(ctx context.Context, u *unit.Unit) error {
	defer dl.notifyDone(u)

	src, err := dl.ResolveMediaSource(ctx, u)
	if err != nil {
		dl.notifyErr(u, err)
		return err
	}

	if u.Writer() == nil {
		f, err := dl.openFile(ctx, u, src)
		if err != nil {
			dl.notifyErr(u, err)
			return err
		}
		defer f.Close()
		u.SetWriter(f)
	}

	switch u.Kind {
	case unit.KindClip:
		return dl.downloadClip(ctx, u, src.ClipSourceURL)
	case unit.KindVOD:
		return dl.downloadVideo(ctx, u, src.VideoMediaList)
	case unit.KindLivestream:
		return dl.recordLivestream(ctx, u, src.StreamMediaList.Source)
	}

	return nil
}
