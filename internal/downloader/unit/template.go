package unit

// const defaultClipTemplate = "{channel}/clips/{slug}_{quality}.mp4"
// const defaultVODTemplate = "{channel}/vods/{id}_{quality}.{ext}"
// const defaultStreamTemplate = "{channel}/streams/{channel}_{stream_id}_{quality}.{ext}"

// func DefaultTemplates() *NamingTemplates {
// 	return &NamingTemplates{
// 		Video:  defaultVODTemplate,
// 		Clip:   defaultClipTemplate,
// 		Stream: defaultStreamTemplate,
// 	}
// }

// type NamingTemplates struct {
// 	Video  string `json:"video"`
// 	Clip   string `json:"clip"`
// 	Stream string `json:"stream"`
// }

// const filenameTemplateSeparator string = "_"

// func (u *Unit) parse(p string) string {
// 	switch p {
// 	case "{channel}":
// 		return u.MediaInfo.Channel
// 	case "{title}":
// 		return u.MediaInfo.Name
// 	case "{id}":
// 		return u.MediaInfo.ID
// 	case "{quality}":
// 		return u.MediaInfo.Quality
// 	case "{date}":
// 		return u.MediaInfo.Date.Format("2006-01-02")
// 	case "{time}":
// 		return u.MediaInfo.Date.Format("15-04-05")
// 	case "{clipper}":
// 		return u.MediaInfo.Clipper
// 	default:
// 		return p
// 	}
// }

// func (u *Unit) parseTemplate(template string) (string, error) {
// 	if template == "" {
// 		return "", errors.New("failed to parse template: provided template is empty")
// 	}

// 	dirparts := strings.Split(template, string(filepath.Separator))
// 	out := make([]string, 0)

// 	for _, part := range dirparts {
// 		filenameParts := strings.Split(part, filenameTemplateSeparator)
// 		if len(filenameParts) > 0 {
// 			var s strings.Builder
// 			for i, p := range filenameParts {
// 				parsed := u.parse(p)
// 				if i != len(filenameParts)-1 {
// 					parsed += filenameTemplateSeparator
// 				}
// 				s.WriteString(parsed)
// 			}
// 			out = append(out, s.String())
// 		} else {
// 			out = append(out, u.parse(part))
// 		}
// 	}

// 	return filepath.Join(out...), nil
// }

// func (u *Unit) ParseFilenameTemplate() error {
// 	fn, err := u.parseTemplate(u.template)
// 	if err != nil {
// 		return err
// 	}
// 	u.filename = fn
// 	return nil
// }
