package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/internal/httputil"
)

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
