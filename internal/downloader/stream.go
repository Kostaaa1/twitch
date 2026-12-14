package downloader

import (
	"context"
	"slices"
	"time"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
)

func sliceFrom(s []*m3u8.Segment, last *m3u8.Segment) ([]*m3u8.Segment, *m3u8.Segment) {
	if len(s) == 0 {
		return nil, last
	}

	if last == nil {
		return s, s[len(s)-1]
	}

	idx := slices.IndexFunc(s, func(seg *m3u8.Segment) bool {
		if seg.URI == last.URI {
			return true
		}
		return false
	})

	if idx == -1 {
		return s, s[len(s)-1]
	}

	if idx+1 >= len(s) {
		return nil, last
	}

	send := s[idx+1:]

	return send, send[len(send)-1]
}

func (dl *Downloader) recordLivestream(ctx context.Context, u *unit.Unit, listSrc string) error {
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
	var fetchedMp4 bool

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errCh:
			return err
		case <-ticker.C:
			list, err := dl.fetchMediaPlaylist(ctx, listSrc)
			if err != nil {
				return err
			}

			if !fetchedMp4 && list.Map != nil && list.Map.URI != "" {
				if err := dl.fetchCopySeg(ctx, u, list.Map.URI); err != nil {
					return err
				}
				fetchedMp4 = true
			}

			segments, last := sliceFrom(list.Segments, lastSegURL)
			if last != nil {
				for _, seg := range segments {
					// if strings.Contains(seg.URI, "Amazon") {
					// 	continue
					// }
					segURLChan <- seg.URI
				}
				lastSegURL = last
			}
		}
	}
}
