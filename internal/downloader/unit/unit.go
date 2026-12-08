package unit

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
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
	uuid uuid.UUID

	ID               string
	Kind             MediaKind
	Quality          QualityKind
	Start            time.Duration
	End              time.Duration
	Error            error
	UnmuteFailStreak atomic.Int32

	w   io.Writer
	Dir string

	// MediaInfo        *MediaInfo
	// dir, filename, ext string
	// template           string

	notifyFn func(Progress)
}

func (u *Unit) Writer() io.Writer { return u.w }

func (u *Unit) parseTwitchURL(url *url.URL) error {
	if !strings.Contains(url.Hostname(), "twitch.tv") {
		return errors.New("'twitch.tv' missing from the URL")
	}

	u.ID = path.Base(url.Path)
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

func (u *Unit) Copy(r io.Reader) (int64, error) {
	n, err := io.Copy(u.w, r)
	if err != nil {
		return 0, err
	}
	u.notifyProgress(n)
	return n, nil
}

func (u *Unit) Write(b []byte) (int, error) {
	n, err := u.w.Write(b)
	if err != nil {
		return 0, err
	}
	u.notifyProgress(int64(n))
	return n, nil
}

func (u *Unit) SetWriter(w io.Writer) {
	u.w = w
}

func (u *Unit) SetProgressNotifier(fn func(Progress)) {
	u.notifyFn = fn
}

// TODO: check if we can remove error from returning since u.Error is set
type UnitOption func(*Unit) error

func WithNotifyFn(fn func(Progress)) UnitOption {
	return func(u *Unit) error {
		u.notifyFn = fn
		return nil
	}
}

func WithWriter(w io.Writer) UnitOption {
	return func(u *Unit) error {
		u.w = w
		return nil
	}
}

func WithPath(dir string) UnitOption {
	return func(u *Unit) error {
		if dir == "" {
			u.Dir, u.Error = os.Getwd()
		} else {
			if err := fileutil.ValidatePath(dir); err != nil {
				return err
			}
			u.Dir = dir
		}
		return nil
	}
}

func WithTimestamps(start, end time.Duration) UnitOption {
	return func(u *Unit) error {
		if u.Kind != KindVOD {
			return nil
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

func WithQuality(q string) UnitOption {
	return func(u *Unit) error {
		u.Quality, u.Error = ParseQuality(q)
		return u.Error
	}
}

func validateStartEnd(start, end time.Duration, totalSec *int) error {
	if end < 0 {
		return fmt.Errorf("")
	}
	if start < 0 {
		return fmt.Errorf("")
	}
	if end != 0 && start >= end {
		return fmt.Errorf("invalid time range: start (%v) must be before end (%v)", start, end)
	}
	return nil
}

func (u *Unit) Validate() error {
	if err := validateStartEnd(u.Start, u.End, nil); err != nil {
		return err
	}
	return nil
}

func New(input string, opts ...UnitOption) *Unit {
	u := &Unit{uuid: uuid.New()}

	if input == "" {
		u.Error = errors.New("missing input: please provide input (clip slug | vod id | channel name to record livestream)")
		return u
	}

	parsedURL, err := url.ParseRequestURI(input)
	if err != nil {
		u.ID = input
	} else {
		u.Error = u.parseTwitchURL(parsedURL)
		if u.Error != nil {
			return u
		}
	}

	u.Kind = discoverUnitKind(u.ID)

	for _, opt := range opts {
		if err := opt(u); err != nil {
			u.Error = err
			return u
		}
	}

	u.Validate()

	return u
}

// implement progress spinner interface
func (u *Unit) GetLabel() string {
	if file, ok := u.w.(*os.File); ok {
		return file.Name()
	}
	return u.ID
}

func (u *Unit) GetID() string {
	return u.uuid.String()
}

func (u *Unit) GetError() error {
	return u.Error
}
