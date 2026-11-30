package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/internal/httputil"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
	"github.com/Kostaaa1/twitch/pkg/twitch/usher"
)

const (
	maxUnmuteFailStreak int32 = 40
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
	transfer     *Transfer
	retryMuteSeg bool
}

func New(gql *gql.Client, http *http.Client) *Downloader {
	return &Downloader{
		usher:        usher.New(http, gql),
		gql:          gql,
		http:         http,
		retryMuteSeg: true,
		transfer:     defaultTransfer(),
	}
}

func (dl *Downloader) Download(ctx context.Context, u *unit.Unit) error {
	defer func() {
		u.CloseWriter()
		u.NotifyDone()
	}()

	if u.Error != nil {
		return u.Error
	}

	switch u.Type {
	case unit.TypeVOD:
		u.Error = dl.downloadVideo(ctx, u)
	case unit.TypeClip:
		u.Error = dl.downloadClip(ctx, u)
	case unit.TypeLivestream:
		u.Error = dl.recordLivestream(ctx, u)
	}

	return u.Error
}

func withSegmentSuffix(segURL, replacer string) string {
	parts := strings.Split(segURL, "/")
	filename := parts[len(parts)-1]

	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	if i := strings.IndexByte(name, '-'); i >= 0 {
		name = name[:i]
	}

	parts[len(parts)-1] = name + replacer + ext
	return strings.Join(parts, "/")
}

func segmentSuffix(segURL string) string {
	_, filename := filepath.Split(segURL)
	name, found := strings.CutSuffix(filename, path.Ext(filename))
	if !found {
		panic("assert: must find the extension")
	}
	parts := strings.Split(name, "-")
	if len(parts) == 1 {
		return ""
	}
	return "-" + parts[1]
}

func (dl *Downloader) fetchCopy(ctx context.Context, unit *unit.Unit, u string) error {
	r, err := dl.fetchSegment(ctx, unit, u)
	if err != nil {
		return err
	}
	if _, err := unit.Copy(r); err != nil {
		return err
	}
	return nil
}

func (dl *Downloader) fetchSegment(ctx context.Context, u *unit.Unit, segURL string) (io.ReadCloser, error) {
	candidates := make([]string, 0)

	recovering := u.UnmuteFailStreak.Load() <= maxUnmuteFailStreak && segmentSuffix(segURL) == "-muted"
	if recovering {
		candidates = append(candidates, withSegmentSuffix(segURL, "-unmuted"))
		candidates = append(candidates, withSegmentSuffix(segURL, ""))
	}
	candidates = append(candidates, segURL)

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

// func (dl *Downloader) fetchTitle(ctx context.Context, u *unit.Unit) (string, error) {
// 	switch u.Type {
// 	case unit.TypeClip:
// 		return dl.gql.ClipTitle(ctx, u.ID)
// 	case unit.TypeVOD:
// 		return dl.gql.VideoTitle(ctx, u.ID)
// 	case unit.TypeLivestream:
// 		return dl.gql.StreamTitle(ctx, u.ID)
// 	}
// 	return "", fmt.Errorf("failed to fetch title for unit.Unit: %s", u.UUID.String())
// }

// func (dl *Downloader) fetchDownload(ctx context.Context, u *unit.Unit, segURL string) error {
// 	r, err := dl.fetchSegment(ctx, u, segURL)
// 	if err != nil {
// 		return err
// 	}
// 	defer r.Close()

// 	if err := dl.openFile(ctx, u); err != nil {
// 		return err
// 	}
// 	written, err := io.Copy(u.w, r)
// 	if err != nil {
// 		return err
// 	}
// 	u.notifyProgress(written)

// 	return nil
// }

// func (dl *Downloader) downloadBytes(ctx context.Context, u *unit.Unit, b []byte) error {
// 	if err := dl.openFile(ctx, u); err != nil {
// 		return err
// 	}
// 	written, err := u.w.Write(b)
// 	if err != nil {
// 		return err
// 	}
// 	u.notifyProgress(int64(written))
// 	return nil
// }
