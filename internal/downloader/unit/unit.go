package unit

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/Kostaaa1/twitch/internal/fileutil"
	"github.com/google/uuid"
)

const (
	maxUnmuteFailStreak int32 = 40
)

type Target struct {
	ChannelName    string
	VodID          string
	ClipSlug       string
	MasterPlaylist string
	MediaPlaylist  string
}

func (t Target) Valdiate() error {
	if t.MasterPlaylist == "" && t.MediaPlaylist == "" && t.ChannelName == "" && t.VodID == "" && t.ClipSlug == "" {
		return errors.New("")
	}
	return nil
}

type Unit struct {
	ID      uuid.UUID
	Target  Target
	Kind    MediaKind
	Quality QualityKind
	Start   time.Duration
	End     time.Duration

	w   io.Writer
	dir string

	SelectedQuality  string
	UnmuteFailStreak atomic.Int32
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
		u.SelectedQuality = quality.String()
		return nil
	}
}

func isDigits(input string) bool {
	if _, parseErr := strconv.ParseInt(input, 10, 64); parseErr == nil {
		return true
	}
	return false
}

func countUpper(s string) int {
	var n int
	for _, chr := range s {
		if chr >= 'A' && chr <= 'Z' {
			n++
		}
	}
	return n
}

func (u *Unit) detectKind(s string) bool {
	ok := true
	switch {
	case isDigits(s):
		u.Kind = KindVOD
		u.Target.VodID = s
	case strings.Contains(s, "-"):
		u.Kind = KindClip
		u.Target.ClipSlug = s
	case strings.Contains(s, "_"), strings.ToLower(s) == s:
		u.Kind = KindLivestream
		u.Target.ChannelName = s
	case len(s) >= 18 && unicode.IsUpper(rune(s[0])) && countUpper(s) >= 4:
		u.Kind = KindClip
		u.Target.ClipSlug = s
	default:
		u.Kind = KindLivestream
		u.Target.ChannelName = s
		ok = false
	}
	return ok
}

func New(input string, opts ...unitOption) (*Unit, error) {
	if input == "" {
		return nil, errors.New("missing input: please provide input (clip slug | vod id | channel name to record livestream)")
	}

	u := &Unit{ID: uuid.New()}

	parsedURL, err := url.ParseRequestURI(input)
	if err == nil {
		if err := u.parseURL(parsedURL); err != nil {
			return nil, err
		}
	}

	if u.Kind == KindUnknown {
		if ok := u.detectKind(input); !ok {
			return nil, errors.New("")
		}
	}

	if u.Kind == KindUnknown {
		return nil, fmt.Errorf("could not tell what %q is: expected a VOD ID, clip slug, channel name, or Twitch/playlist URL", input)
	}

	if err := u.Target.Valdiate(); err != nil {
		return nil, err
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
	if u.Target.ChannelName != "" {
		label = u.Target.ChannelName
	}
	if u.Target.VodID != "" {
		label = u.Target.VodID
	}
	if u.Target.ClipSlug != "" {
		label = u.Target.ChannelName
	}
	if file, ok := u.w.(*os.File); ok {
		_, label = filepath.Split(file.Name())
	}
	return
}
