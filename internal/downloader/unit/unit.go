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
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
	"github.com/google/uuid"
)

type MediaInfo struct {
	ID      string
	Channel string
	Quality string
	Name    string
	Clipper string
	Date    time.Time
}

func (u *Unit) SetMediaInfo(info *gql.MediaInfo) {
	u.mediaInfo = &MediaInfo{
		ID:      u.ID,
		Channel: info.Channel,
		Quality: u.Quality.String(),
		Name:    info.Title,
		Clipper: info.Clipper,
		Date:    info.CreatedAt,
	}
}

type Unit struct {
	UUID    uuid.UUID
	ID      string
	Type    MediaKind
	Quality QualityKind
	Start   time.Duration
	End     time.Duration
	Error   error

	w io.Writer

	dir, filename, ext string
	template           string

	mediaInfo        *MediaInfo
	UnmuteFailStreak atomic.Int32

	total    float64
	notifyFn func(Progress)
}

func (u *Unit) EnforceWriter(segURL string) error {
	if u.w != nil {
		return nil
	}

	if u.ext == "" {
		paramID := strings.LastIndex(segURL, "?")
		if paramID != -1 {
			u.ext = filepath.Ext(segURL[:paramID])
		} else {
			u.ext = filepath.Ext(segURL)
		}
	}

	if u.dir == "" {
		return errors.New("missing dir")
	}
	if u.filename == "" {
		return errors.New("missing file name")
	}
	if u.ext == "" {
		return errors.New("missing file extension")
	}

	fullpath := filepath.Join(u.dir, u.filename+u.ext)
	dir, filename := filepath.Split(fullpath)
	filename = fileutil.SanitizeFilename(filename)

	fullpath = filepath.Join(dir, filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	u.w, u.Error = os.OpenFile(fullpath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)

	return u.Error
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

func (u *Unit) SetProgressNotifier(fn func(Progress)) { u.notifyFn = fn }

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
			u.dir, u.Error = os.Getwd()
		} else {
			if err := fileutil.ValidatePath(dir); err != nil {
				return err
			}
			u.dir = dir
		}
		return nil
	}
}

func WithTimestamps(start, end time.Duration) UnitOption {
	return func(u *Unit) error {
		if u.Type != KindVOD {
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
	if u.w == nil && u.dir == "" && u.filename == "" {
		return errors.New("missing writer or pathname: must provide either")
	}
	return nil
}

const defaultTemplate = "{channel}/{id}_{title}_{quality}"

// TODO:
const defaultVODTemplate = "{channel}/vods/{id}_{quality}.{ext}"
const defaultClipTemplate = "{channel}/clips/{slug}_{quality}.{ext}"
const defaultStreamTemplate = "{channel}/streams/{channel_name}_{stream_id}_{quality}.{ext}"

// clip:   {channel}/clips/{date}_{slug}_{title60}.mp4
// vod:    {channel}/vods/{date}_{id}[_{start}-{end}]_{title60}.{ext}
// stream: {channel}/streams/{date}_{time}_{streamid}_{title60}.{ext}

func New(input string, opts ...UnitOption) *Unit {
	u := &Unit{
		UUID:     uuid.New(),
		template: defaultTemplate,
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

	u.Type = discoverUnitKind(u.ID)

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
