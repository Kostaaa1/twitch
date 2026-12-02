package downloader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/internal/httputil"
)

func sliceFrom[T comparable](s []T, last T) ([]T, T) {
	if len(s) == 0 {
		return nil, last
	}

	idx := slices.Index(s, last)
	if idx == -1 {
		return s, s[len(s)-1]
	}

	if idx+1 >= len(s) {
		return nil, last
	}

	send := s[idx+1:]
	return send, send[len(send)-1]
}

func (dl *Downloader) streamVariantPlaylist(ctx context.Context, channel string, q unit.QualityKind) (*m3u8.VariantPlaylist, error) {
	master, err := dl.usher.MasterPlaylistStream(ctx, channel)
	if err != nil {
		return nil, err
	}
	list, err := master.VariantPlaylistByQuality(q.String())
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (dl *Downloader) recordLivestream(ctx context.Context, u *unit.Unit, list *m3u8.VariantPlaylist) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	segURLChan := make(chan string, 32)
	defer close(segURLChan)

	errCh := make(chan error, 1)

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case segURL, ok := <-segURLChan:
				if !ok {
					return
				}
				if err := dl.fetchCopySeg(ctx, u, segURL); err != nil {
					errCh <- err
					close(errCh)
					return
				}
			}
		}
	}()

	var lastSegURL *m3u8.Segment

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errCh:
			return err
		case <-ticker.C:
			resp, err := httputil.Do(ctx, dl.http, list.Source, http.MethodGet, nil, nil)
			if err != nil {
				return err
			}

			code := resp.StatusCode
			if code == http.StatusNotFound {
				resp.Body.Close()
				return errors.New("playlist not found - channel is not currently live")
			}

			if code < 200 || code >= 300 {
				resp.Body.Close()
				return fmt.Errorf("non success code for livestream playlist: playlist=%s code=%d", list.Source, code)
			}

			list, err := m3u8.ParseMediaPlaylist(resp.Body, list.Source)
			if err != nil {
				return err
			}

			u.EnforceExtFromURL(list.Segments[0].URI)
			if err := u.EnforceWriter(); err != nil {
				return err
			}

			// s := bufio.NewScanner(resp.Body)
			// segments := make([]string, 0)
			// for s.Scan() {
			// 	if s.Err() != nil {
			// 		resp.Body.Close()
			// 		return s.Err()
			// 	}
			// 	line := s.Text()
			// 	if strings.HasPrefix(line, "#EXTINF") {
			// 		if strings.Contains(line, "Amazon") {
			// 			continue
			// 		}
			// 		s.Scan()
			// 		segments = append(segments, line)
			// 	}
			// }

			seen, last := sliceFrom(list.Segments, lastSegURL)
			if last != nil {
				for _, seg := range seen {
					if strings.Contains(seg.URI, "Amazon") {
						continue
					}
					segURLChan <- seg.URI
				}
				lastSegURL = last
			}

			resp.Body.Close()
		}
	}
}
