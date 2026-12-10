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
	ID               uuid.UUID
	Target           string
	Kind             MediaKind
	Quality          QualityKind
	Start            time.Duration
	End              time.Duration
	UnmuteFailStreak atomic.Int32

	w   io.Writer
	Dir string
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
			u.Dir = dir
			return nil
		}

		if err := fileutil.ValidatePath(dir); err != nil {
			return err
		}
		u.Dir = dir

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
		q, err := ParseQuality(q)
		if err != nil {
			return err
		}
		u.Quality = q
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
		if err := u.parseTwitchURL(parsedURL); err != nil {
			return nil, err
		}
	}

	u.Kind = discoverUnitKind(u.Target)

	for _, opt := range opts {
		if err := opt(u); err != nil {
			return nil, err
		}
	}

	return u, nil
}

// TODO: this should be removed
func (u *Unit) Label() string {
	if file, ok := u.w.(*os.File); ok {
		return file.Name()
	}
	return u.Target
}
