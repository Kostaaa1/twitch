package unit

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Kostaaa1/twitch/internal/fileutil"
	"github.com/google/uuid"
)

type Metadata struct {
	ID      string
	Channel string
	Quality string
	Name    string
	Clipper string
	Date    time.Time
}

type Unit struct {
	UUID       uuid.UUID
	ID         string
	Type       MediaType
	Quality    QualityType
	Start, End time.Duration
	Error      error

	input              string
	w                  io.Writer
	dir, filename, ext string
	total              float64
	template           string

	metadata         *Metadata
	UnmuteFailStreak atomic.Int32
	notifyFn         func(Progress)
}

// TODO: revisit which params can be parsed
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

// ext must be discovered by checking playlist
func (u *Unit) SetExtFromURL(segURL string) error {
	if u.w != nil || u.ext != "" {
		return nil
	}
	paramID := strings.LastIndex(segURL, "?")
	if paramID != -1 {
		u.ext = filepath.Ext(segURL[:paramID])
	} else {
		u.ext = filepath.Ext(segURL)
	}
	return nil
}

// TODO: add template parsing
func (u *Unit) openFile() error {
	if u.w != nil {
		return nil
	}
	if u.dir == "" {
		return errors.New("missing dir")
	}
	if u.ext == "" {
		return errors.New("missing file extension")
	}

	// if u.filename == "" {
	// title, err := dl.fetchTitle(ctx, u)
	// if err != nil {
	// 	return err
	// }
	// u.filename = title
	// }

	f, err := fileutil.Open(u.dir, u.filename, u.ext)
	if err != nil {
		return err
	}
	u.w = f

	return nil
}

func (u *Unit) Copy(r io.ReadCloser) (int64, error) {
	if err := u.openFile(); err != nil {
		return -1, err
	}

	copied, err := io.Copy(u.w, r)
	if err != nil {
		return -1, err
	}

	u.notifyProgress(copied)

	return copied, nil
}

func (u *Unit) Write(b []byte) (int, error) {
	if err := u.openFile(); err != nil {
		return -1, err
	}

	written, err := u.w.Write(b)
	if err != nil {
		return -1, err
	}

	u.notifyProgress(int64(written))

	return written, nil
}

func (u *Unit) SetProgressNotifier(fn func(Progress)) { u.notifyFn = fn }

func (u *Unit) CloseWriter() error {
	if f, ok := u.w.(io.WriteCloser); ok && f != nil {
		return f.Close()
	}
	return nil
}

type UnitOption func(*Unit) error

func WithTemplate(template string) UnitOption {
	return func(u *Unit) error {
		u.template = template
		return nil
	}
}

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

func WithPath(dir string, forceDir bool) UnitOption {
	return func(u *Unit) error {
		if err := fileutil.ParsePath(dir, forceDir); err != nil {
			return err
		}
		u.dir = dir
		return nil
	}
}

func WithTimestamps(start, end time.Duration) UnitOption {
	return func(u *Unit) error {
		if u.Type != TypeVOD {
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

func ValidateStartEnd(start, end time.Duration, totalSec *int) error {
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
	if err := ValidateStartEnd(u.Start, u.End, nil); err != nil {
		return err
	}
	if u.w == nil && u.dir == "" {
		return errors.New("missing writer or pathname: must provide either")
	}
	return nil
}

func New(input string, opts ...UnitOption) *Unit {
	u := &Unit{
		UUID:  uuid.New(),
		input: input,
	}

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

	u.Type = discoverUnitType(u.ID)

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
func (u *Unit) GetLabel() (label string) {
	if u.filename == "" {
		label = u.ID
		return
	}
	label = u.filename
	return
}

func (u *Unit) GetID() string {
	return u.UUID.String()
}

func (u *Unit) GetError() error {
	return u.Error
}
