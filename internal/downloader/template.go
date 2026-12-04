package downloader

import (
	"path/filepath"
	"strings"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
)

const (
	defaultClipTemplate = "{channel}/clips/{date}_{slug}_{quality}"
	defaultVODTemplate  = "{channel}/vods/{date}_{id}_{quality}"
	// defaultVODTemplate    = "{channel}/vods/{id}_{quality}_[{start}-{eend}]"
	defaultStreamTemplate = "{channel}/streams/{date}_{time}_{quality}"
)

type FilenameTemplate struct {
	Video  string `json:"video"`
	Clip   string `json:"clip"`
	Stream string `json:"stream"`
}

func DefaultFilenameTemplates() *FilenameTemplate {
	return &FilenameTemplate{
		Video:  defaultVODTemplate,
		Clip:   defaultClipTemplate,
		Stream: defaultStreamTemplate,
	}
}

func (dl *Downloader) parse(u *unit.Unit, p string) string {
	switch p {
	case "channel":
		return u.MediaInfo.Channel
	case "title":
		return u.MediaInfo.Name
	case "id", "slug":
		return u.MediaInfo.ID
	case "quality":
		return u.MediaInfo.Quality
	case "date":
		return u.MediaInfo.Date.Format("2006-01-02")
	case "time":
		return u.MediaInfo.Date.Format("15-04-05")
	case "clipper":
		return u.MediaInfo.Clipper
	case "stream_id":
		return u.MediaInfo.StreamID
	default:
		return p
	}
}

func (dl *Downloader) unitTemplate(u *unit.Unit) string {
	switch u.Type {
	case unit.KindVOD:
		return dl.templates.Video
	case unit.KindClip:
		return dl.templates.Clip
	case unit.KindLivestream:
		return dl.templates.Stream
	default:
		return ""
	}
}

func (dl *Downloader) ParseFilenameTemplate(u *unit.Unit) (string, error) {
	template := dl.unitTemplate(u)

	parts := strings.Split(template, string(filepath.Separator))
	out := make([]string, 0)

	curlyOpenedID := -1

	for _, part := range parts {
		var word strings.Builder
		for i, r := range part {
			switch r {
			case '{':
				curlyOpenedID = i
			case '}':
				word.WriteString(dl.parse(u, part[curlyOpenedID+1:i]))
				curlyOpenedID = -1
			default:
				if curlyOpenedID == -1 {
					word.WriteRune(r)
				}
			}
		}
		out = append(out, word.String())
	}

	return filepath.Join(out...), nil
}
