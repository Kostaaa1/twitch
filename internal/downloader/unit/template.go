package unit

import (
	"errors"
	"path/filepath"
	"strings"
)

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
	if template == "" {
		return "", errors.New("failed to parse template: provided template is empty")
	}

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
