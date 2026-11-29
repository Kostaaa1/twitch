package downloader

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Kostaaa1/twitch/internal/fileutil"
	"github.com/google/uuid"
)

const (
	maxUnmuteFailStreak int32 = 40
)

type Metadata struct {
	ID      string // VOD id or clip slug
	Channel string // channel name
	Quality string // the quality actually downloaded, e.g. "1080p60" (not "best")
	Name    string // title
	Clipper string // clips only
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

	metadata         *Metadata
	unmuteFailStreak atomic.Int32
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

func discoverUnitType(input string) MediaType {
	if _, parseErr := strconv.ParseInt(input, 10, 64); parseErr == nil {
		return TypeVOD
	}
	if len(input) > 25 {
		return TypeClip
	}
	return TypeLivestream
}

const filenameTemplateSeparator string = "_"

func (u *Unit) parseTemplate(p string) string {
	switch p {
	case "{channel}":
		return u.metadata.Channel
	case "{name}":
		return u.metadata.Name
	case "{id}":
		return u.metadata.ID
	case "{quality}":
		return u.metadata.Quality
	case "{date}":
		return u.metadata.Date.Format("2006-01-02")
	case "{time}":
		return u.metadata.Date.Format("15-04-05")
	case "{clipper}":
		return u.metadata.Clipper
	default:
		return p
	}
}

func (u *Unit) parseFilenameTemplate(parts []string) string {
	var s strings.Builder
	for i, p := range parts {
		parsed := u.parseTemplate(p)
		if i != len(parts)-1 {
			parsed += filenameTemplateSeparator
		}
		s.WriteString(parsed)
	}
	return s.String()
}

func (u *Unit) ParseTemplate(template string) (string, error) {
	parts := strings.Split(template, string(filepath.Separator))

	out := make([]string, 0)

	for _, part := range parts {
		p := strings.Split(part, filenameTemplateSeparator)
		if len(p) > 0 {
			out = append(out, u.parseFilenameTemplate(p))
		} else {
			out = append(out, u.parseTemplate(part))
		}
	}

	return filepath.Join(out...), nil
}

func (u *Unit) setFileExt(segURL string) error {
	if u.w != nil || u.ext != "" {
		return nil
	}
	// ext must be discovered by checking playlist
	// if u.ext != "" {
	// 	return errors.New("ext already provided")
	// }
	paramID := strings.LastIndex(segURL, "?")
	if paramID != -1 {
		u.ext = filepath.Ext(segURL[:paramID])
	} else {
		u.ext = filepath.Ext(segURL)
	}
	return nil
}

func (u *Unit) SetProgressNotifier(fn func(Progress)) { u.notifyFn = fn }

func (u *Unit) CloseWriter() error {
	if f, ok := u.w.(io.WriteCloser); ok && f != nil {
		return f.Close()
	}
	return nil
}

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

func NewUnit(input string, opts ...UnitOption) *Unit {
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
