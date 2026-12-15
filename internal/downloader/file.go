package downloader

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/internal/fileutil"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
)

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

func unitFileExt(u *unit.Unit, src *mediaSource) (string, error) {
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
func (dl *Downloader) openFile(ctx context.Context, u *unit.Unit, src *mediaSource) (*os.File, error) {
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
