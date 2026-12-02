package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/internal/httputil"
	"golang.org/x/sync/errgroup"
)

func buildSegURL(playlistURL, path string) string {
	lastIndex := strings.LastIndex(playlistURL, "/")
	return fmt.Sprintf("%s/%s", playlistURL[:lastIndex], path)
}

func (dl *Downloader) videoVariantPlaylist(ctx context.Context, vodID string, q unit.QualityKind) (*m3u8.VariantPlaylist, error) {
	master, err := dl.usher.MasterPlaylistVideo(ctx, vodID)
	if err != nil {
		return nil, err
	}
	variant, err := master.VariantPlaylistByQuality(q.String())
	if err != nil {
		return nil, err
	}
	return variant, nil
}

func (dl *Downloader) videoMediaPlaylist(ctx context.Context, u *unit.Unit, variant *m3u8.VariantPlaylist) (*m3u8.MediaPlaylist, error) {
	resp, err := httputil.Do(ctx, dl.http, variant.Source, http.MethodGet, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	list, err := m3u8.ParseMediaPlaylist(resp.Body, variant.Source)
	if err != nil {
		return nil, err
	}

	if err := list.Truncate(u.Start, u.End); err != nil {
		return nil, err
	}

	if list.Map != nil && list.Map.URI != "" {
		if err := dl.fetchCopySeg(ctx, u, buildSegURL(list.Source, list.Map.URI)); err != nil {
			return nil, err
		}
	}

	return list, nil
}

func (dl *Downloader) downloadVideo(ctx context.Context, u *unit.Unit, variant *m3u8.VariantPlaylist) error {
	list, err := dl.videoMediaPlaylist(ctx, u, variant)
	if err != nil {
		return err
	}

	// TODO: allocate data channels
	results := make([]chan []byte, len(list.Segments))
	for i := 0; i < len(list.Segments); i++ {
		results[i] = make(chan []byte, 1)
	}

	currentChunk := atomic.Uint32{}
	depth := make(chan struct{}, dl.transfer.MaxReadAheadPerUnit)

	g, ctx := errgroup.WithContext(ctx)

	u.EnforceExtFromURL(list.Segments[0].URI)
	if err := u.EnforceWriter(); err != nil {
		return err
	}

	for i := 0; i < dl.transfer.MaxWorkersPerUnit; i++ {
		g.Go(func() error {
			for {
				chunkIdx := int(currentChunk.Add(1) - 1)
				if chunkIdx >= len(list.Segments) {
					return nil
				}

				select {
				case depth <- struct{}{}:
				case <-ctx.Done():
					return ctx.Err()
				}

				seg := list.Segments[chunkIdx]
				segURL := buildSegURL(list.Source, seg.URI)

				body, err := dl.fetchSegment(ctx, u, segURL)
				if err != nil {
					return err
				}

				// read all in order to free the connection
				b, err := io.ReadAll(body)
				body.Close()

				if err != nil {
					return err
				}

				results[chunkIdx] <- b
				close(results[chunkIdx])
			}
		})
	}

	g.Go(func() error {
		for i := 0; i < len(list.Segments); i++ {
			select {
			case <-depth:
			case <-ctx.Done():
				return ctx.Err()
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case b := <-results[i]:
				if _, err := u.Write(b); err != nil {
					return err
				}
			}
		}

		return nil
	})

	return g.Wait()
}
