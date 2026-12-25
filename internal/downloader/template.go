package downloader

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
)

const (
	defaultClipTemplate     = "{channel}/clips/{date}_{slug}_{quality}"
	defaultVODTemplate      = "{channel}/vods/{date}_{id}_{quality}"
	defaultStreamTemplate   = "{channel}/streams/{current_date}_{title}_{quality}"
	defaultPlaylistTemplate = "playlists/{current_date}"
)

type FilenameTemplate struct {
	Video  string `json:"video"`
	Clip   string `json:"clip"`
	Stream string `json:"stream"`
	// Playlist string `json:"playlist"`
}

func DefaultFilenameTemplates() *FilenameTemplate {
	return &FilenameTemplate{
		Video:  defaultVODTemplate,
		Clip:   defaultClipTemplate,
		Stream: defaultStreamTemplate,
	}
}

func (dl *Downloader) parse(u *unit.Unit, info *gql.MediaInfo, p string) string {
	switch p {
	case "channel":
		return info.Channel
	case "title":
		return info.Title
	case "id":
		return u.Target.VodID
	case "slug":
		return u.Target.ClipSlug
	case "quality":
		return u.SelectedQuality
	case "date":
		return info.CreatedAt.Format("2006-01-02")
	case "time":
		return info.CreatedAt.Format("15-04-05")
	case "current_date":
		return time.Now().Format("2006-01-02 15-04-05")
	case "clipper":
		return info.Clipper
	case "stream_id":
		return info.StreamID
	default:
		return p
	}
}

func (dl *Downloader) unitTemplate(kind unit.MediaKind) string {
	switch kind {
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

// TODO: return error if bracket hasnt closed
func (dl *Downloader) ParseFilenameTemplate(u *unit.Unit, info *gql.MediaInfo) (string, error) {
	template := dl.unitTemplate(u.Kind)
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
				word.WriteString(dl.parse(u, info, part[curlyOpenedID+1:i]))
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
