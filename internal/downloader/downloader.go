package downloader

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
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
	log               *slog.Logger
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

func WithLogger(log *slog.Logger) downloaderOptFn {
	return func(dl *Downloader) {
		dl.log = log
	}
}

func New(gql *gql.Client, http *http.Client, opts ...downloaderOptFn) *Downloader {
	templates := DefaultFilenameTemplates()
	dl := &Downloader{
		usher:             usher.New(http, gql),
		gql:               gql,
		http:              http,
		retryMuteSeg:      true,
		transfer:          defaultTransfer(),
		templates:         templates,
		log:               slog.New(slog.DiscardHandler),
		disabledOverwrite: false,
		notifyFn:          nil,
	}
	for _, opt := range opts {
		opt(dl)
	}
	return dl
}

func (u *Downloader) SetProgressNotifier(fn func(Progress)) { u.notifyFn = fn }

func (dl *Downloader) unitLogger(u *unit.Unit) *slog.Logger {
	return dl.log.With("id", u.ID.String(), "target", u.Target, "kind", u.Kind.String())
}

func (dl *Downloader) Download(ctx context.Context, u *unit.Unit) (err error) {
	log := dl.unitLogger(u)
	startTime := time.Now()
	log.Info("download started", "quality", u.Quality.String(), "start", u.Start.String(), "end", u.End.String())

	defer func() {
		elapsed := time.Since(startTime).Round(time.Millisecond).String()
		switch {
		case err == nil:
			log.Info("download finished", "elapsed", elapsed)
		case errors.Is(err, context.Canceled):
			log.Info("download canceled", "elapsed", elapsed)
		default:
			log.Error("download failed", "elapsed", elapsed, "error", err)
		}
	}()

	src, err := dl.resolveMediaSource(ctx, u)
	if err != nil {
		return err
	}

	if u.Writer() == nil {
		f, err := dl.openFile(ctx, u, src)
		if err != nil {
			return err
		}
		defer func() {
			f.Close()
			if err := os.Rename(f.Name(), strings.TrimSuffix(f.Name(), ".part")); err != nil {
				log.Error("failed to rename the file", "filename", f.Name(), "error", err)
			}
		}()
		u.SetWriter(f)
		log.Info("output file opened", "path", f.Name())
	} else {
		log.Info("using provided writer", "writer", fmt.Sprintf("%T", u.Writer()))
	}

	switch u.Kind {
	case unit.KindClip:
		log.Info("downloading clip")
		return dl.downloadClip(ctx, u, src.ClipSourceURL)
	case unit.KindVOD:
		log.Info("downloading video", "playlist_segments", len(src.VideoMediaList.Segments))
		return dl.downloadVideo(ctx, u, src.VideoMediaList)
	case unit.KindLivestream:
		log.Info("recording livestream")
		return dl.recordLivestream(ctx, u, src.StreamMediaList.SourceURL)
	}

	return nil
}
