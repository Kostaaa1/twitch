package unit

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Kostaaa1/twitch/internal/fileutil"
	"github.com/google/uuid"
)

const (
	maxUnmuteFailStreak int32 = 40
)

type Unit struct {
	ID               uuid.UUID
	Target           string
	Kind             MediaKind
	Quality          QualityKind
	Start            time.Duration
	End              time.Duration
	UnmuteFailStreak atomic.Int32

	MasterPlaylistURL string
	MediaPlaylistURL  string

	w   io.Writer
	dir string
}

func (u *Unit) Dir() string           { return u.dir }
func (u *Unit) Writer() io.Writer     { return u.w }
func (u *Unit) SetWriter(w io.Writer) { u.w = w }

type unitOption func(*Unit) error

func WithWriter(w io.Writer) unitOption {
	return func(u *Unit) error {
		u.w = w
		return nil
	}
}

func WithPath(dir string) unitOption {
	return func(u *Unit) error {
		if dir == "" {
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			u.dir = dir
			return nil
		}

		if err := fileutil.ValidatePath(dir); err != nil {
			return err
		}
		u.dir = dir

		return nil
	}
}

func validateStartEnd(start, end time.Duration) error {
	if start < 0 {
		return fmt.Errorf("invalid start time: %v must not be negative", start)
	}
	if end < 0 {
		return fmt.Errorf("invalid end time: %v must not be negative", end)
	}
	if end != 0 && start >= end {
		return fmt.Errorf("invalid time range: start (%v) must be before end (%v)", start, end)
	}
	return nil
}

func WithTimestamps(start, end time.Duration) unitOption {
	return func(u *Unit) error {
		if u.Kind != KindVOD {
			return nil
		}
		if err := validateStartEnd(start, end); err != nil {
			return err
		}
		if start != 0 {
			u.Start = start
		}
		if end != 0 {
			u.End = end
		}
		return nil
	}
}

func WithQuality(q string) unitOption {
	return func(u *Unit) error {
		quality, err := ParseQuality(q)
		if err != nil {
			return err
		}
		u.Quality = quality
		return nil
	}
}

func New(input string, opts ...unitOption) (*Unit, error) {
	u := &Unit{ID: uuid.New()}

	if input == "" {
		return nil, errors.New("missing input: please provide input (clip slug | vod id | channel name to record livestream)")
	}

	parsedURL, err := url.ParseRequestURI(input)
	if err != nil {
		u.Target = input
	} else {
		if err := u.parseURL(parsedURL); err != nil {
			return nil, err
		}
	}

	if u.Kind == KindUnknown {
		u.Kind = discoverUnitKind(u.Target)
	}

	if u.Kind == KindUnknown {
		return nil, fmt.Errorf("could not tell what %q is: expected a VOD ID, clip slug, channel name, or Twitch/playlist URL", input)
	}

	for _, opt := range opts {
		if err := opt(u); err != nil {
			return nil, err
		}
	}

	return u, nil
}

// TODO: this should be removed
func (u *Unit) Label() (label string) {
	label = u.Target
	if file, ok := u.w.(*os.File); ok {
		_, label = filepath.Split(file.Name())
	}
	return
}

func (u *Unit) parseTwitchURL(url *url.URL) error {
	if !strings.Contains(url.Hostname(), "twitch.tv") {
		return errors.New("'twitch.tv' missing from the URL")
	}
	u.Target = path.Base(url.Path)
	if u.Start == 0 {
		if t := url.Query().Get("t"); t != "" {
			s, err := time.ParseDuration(t)
			if err != nil {
				return err
			}
			u.Start = s
		}
	}
	return nil
}

func (u *Unit) parseURL(url *url.URL) error {
	urlstr := url.String()
	ext := path.Ext(url.Path)
	host := url.Host
	path := url.Path

	switch {
	case host == "twitch.tv" || strings.HasSuffix(host, "twitch.tv"):
		return u.parseTwitchURL(url)
	case host == "usher.ttvnw.net" || strings.HasSuffix(host, "usher.ttvnw.net"):
		if ext != "" && ext != ".m3u8" {
			return fmt.Errorf("invalid usher URL: expected a .m3u8 playlist: %s", path)
		}

		pp := strings.Split(strings.Trim(path, "/"), "/")
		if len(pp) < 2 {
			return fmt.Errorf("invalid usher URL: path too short: %s", path)
		}

		value := strings.TrimSuffix(pp[len(pp)-1], ".m3u8")
		if len(value) == 0 {
			return fmt.Errorf("invalid usher URL: missing VOD ID or channel name: %s", path)
		}

		switch pp[0] {
		case "api":
			u.Target = value
			u.Kind = KindLivestream
			u.MasterPlaylistURL = urlstr
		case "vod":
			u.Target = value
			u.Kind = KindVOD
			u.MasterPlaylistURL = urlstr
		default:
			return fmt.Errorf("invalid usher URL: expected /vod/... or /api/.../hls/..., got: %s", path)
		}
	default:
		if ext != "" && ext != ".m3u8" {
			return fmt.Errorf("invalid playlist URL: expected a .m3u8 playlist: %s", path)
		}

		switch {
		case strings.HasSuffix(host, ".playlist.ttvnw.net"):
			u.MediaPlaylistURL = urlstr
			u.Kind = KindLivestream
		case strings.HasSuffix(host, ".cloudfront.net"):
			pp := strings.Split(strings.Trim(path, "/"), "/")
			if len(pp) < 2 {
				return errors.New("")
			}

			dataparts := strings.Split(pp[0], "_")
			if len(dataparts) < 2 {
				return errors.New("")
			}

			u.Target = dataparts[1]
			u.MediaPlaylistURL = urlstr
			u.Kind = KindVOD
		default:
			return fmt.Errorf("unsupported URL host: %s (expected twitch.tv, usher.ttvnw.net, *.playlist.ttvnw.net or *.cloudfront.net)", url.Host)
		}
	}

	return nil
}
