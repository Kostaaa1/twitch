package downloader

// Template tests. The unit gets its MediaInfo after the GQL fetch; here it is
// set directly. ParseFilenameTemplate returns a relative path without extension.
//
// Placeholders: {channel} {clipper} {title} {id} {slug} {stream_id} {quality} {date} {time}
// {date} -> 2006-01-02, {time} -> 15-04-05 (no colons, they're not allowed on Windows)

// renderTemplate builds a unit the way the CLI does, attaches MediaInfo as if it
// had already been fetched, and renders tmpl with a downloader that uses tmpl
// for every media kind.
// func renderTemplate(t *testing.T, tmpl string, meta unit.MediaInfo) (string, error) {
// 	t.Helper()
// 	u := unit.New(meta.ID)
// 	require.NoError(t, u.Error)
// 	u.MediaInfo = &meta
// 	return newTemplateDownloader(tmpl).ParseFilenameTemplate(u)
// }

// func newTemplateDownloader(tmpl string) *Downloader {
// 	return &Downloader{
// 		templates: &FilenameTemplate{Video: tmpl, Clip: tmpl, Stream: tmpl},
// 	}
// }

// var (
// 	vodMeta = unit.MediaInfo{
// 		Channel: "xqc",
// 		Name:    "GTA RP day 3",
// 		ID:      "2926188923",
// 		Quality: "1080p60",
// 		Date:    time.Date(2026, 11, 23, 20, 15, 0, 0, time.UTC),
// 	}
// 	clipMeta = unit.MediaInfo{
// 		Channel: "xqc",
// 		Clipper: "forsen",
// 		Name:    "insane play",
// 		ID:      "DeliciousDelightfulPicklesWOOP",
// 		Quality: "1080p60",
// 		Date:    time.Date(2026, 11, 20, 9, 30, 0, 0, time.UTC),
// 	}
// 	streamMeta = unit.MediaInfo{
// 		Channel: "xqc",
// 		Name:    "GTA RP day 4",
// 		ID:      "xqc",
// 		Quality: "720p60",
// 		Date:    time.Date(2026, 11, 27, 18, 4, 11, 0, time.UTC),
// 	}
// )

// func TestTemplate(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		tmpl string
// 		data unit.MediaInfo
// 		want string // slash-separated, compared with filepath.FromSlash
// 	}{
// 		{"video", "{date}_{title}_{id}", vodMeta, "2026-11-23_GTA RP day 3_2926188923"},
// 		{"clip", "{channel}/clips/{date}_{title}_{id}", clipMeta, "xqc/clips/2026-11-20_insane play_DeliciousDelightfulPicklesWOOP"},
// 		{"clip slug", "{channel}/clips/{slug}_{quality}", clipMeta, "xqc/clips/DeliciousDelightfulPicklesWOOP_1080p60"},
// 		{"stream", "{channel}/live/{date}_{time}", streamMeta, "xqc/live/2026-11-27_18-04-11"},
// 		{"folder per channel", "{channel}/{date}_{title}_{id}", vodMeta, "xqc/2026-11-23_GTA RP day 3_2926188923"},
// 		{"folder per day", "{channel}/{date}/{title}_{id}", vodMeta, "xqc/2026-11-23/GTA RP day 3_2926188923"},
// 		{"id only", "{id}", vodMeta, "2926188923"},
// 		{"with quality", "{channel}_{title}_{quality}_{id}", vodMeta, "xqc_GTA RP day 3_1080p60_2926188923"},
// 		{"fixed subfolder", "archive/{channel}/{date}_{id}", vodMeta, "archive/xqc/2026-11-23_2926188923"},
// 		{"clip with clipper", "{channel}/clips/{clipper}_{title}_{id}", clipMeta, "xqc/clips/forsen_insane play_DeliciousDelightfulPicklesWOOP"},
// 		{"clip by clipper and quality", "{clipper}/{quality}_{id}", clipMeta, "forsen/1080p60_DeliciousDelightfulPicklesWOOP"},
// 		{"stream with quality", "{channel}/live/{date}_{time}_{quality}", streamMeta, "xqc/live/2026-11-27_18-04-11_720p60"},
// 		{"placeholder used twice", "{id}/{id}", vodMeta, "2926188923/2926188923"},
// 		{"no separator between placeholders", "{channel}{id}", vodMeta, "xqc2926188923"},
// 		{"no placeholders", "video", vodMeta, "video"},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got, err := renderTemplate(t, tt.tmpl, tt.data)
// 			require.NoError(t, err)
// 			require.Equal(t, filepath.FromSlash(tt.want), got)
// 		})
// 	}
// }

// func TestTemplate_SanitizesValues(t *testing.T) {
// 	with := func(d unit.MediaInfo, edit func(*unit.MediaInfo)) unit.MediaInfo {
// 		edit(&d)
// 		return d
// 	}

// 	tests := []struct {
// 		name string
// 		tmpl string
// 		data unit.MediaInfo
// 		want string
// 	}{
// 		{"slash in title doesn't create a folder", "{title}_{id}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = "AC/DC reaction" }),
// 			"AC_DC reaction_2926188923"},
// 		{"backslash in title", "{title}_{id}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = `a\b` }),
// 			"a_b_2926188923"},
// 		{"reserved characters", "{title}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = `what?? 🦑🦑` }),
// 			"what__ 🦑🦑"},
// 		{"all reserved characters", "{title}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = `a:b*c"d<e>f|g` }),
// 			"a_b_c_d_e_f_g"},
// 		{"control characters", "{title}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = "line1\nline2\ttab" }),
// 			"line1_line2_tab"},
// 		{"surrounding spaces trimmed", "{title}_{id}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = "   spaced   " }),
// 			"spaced_2926188923"},
// 		{"trailing dots trimmed", "{title}_{id}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = "wait..." }),
// 			"wait_2926188923"},
// 		{"empty title falls back to id", "{title}_{id}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = "" }),
// 			"2926188923_2926188923"},
// 		{"whitespace-only title falls back to id", "{title}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = "   " }),
// 			"2926188923"},
// 		{"dots-only title falls back to id", "{title}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = ".." }),
// 			"2926188923"},
// 		{"slash in clipper", "{clipper}/{id}",
// 			with(clipMeta, func(d *unit.MediaInfo) { d.Clipper = "a/b" }),
// 			"a_b/DeliciousDelightfulPicklesWOOP"},
// 		{"long title cut to 60 bytes, id kept", "{title}_{id}",
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = strings.Repeat("a", 300) }),
// 			strings.Repeat("a", 60) + "_2926188923"},
// 		{"cut never splits a multi-byte character", "{title}",
// 			// 1 + 20*4 = 81 bytes; 15 squids would be 61 bytes, so only 14 fit
// 			with(vodMeta, func(d *unit.MediaInfo) { d.Name = "a" + strings.Repeat("🦑", 20) }),
// 			"a" + strings.Repeat("🦑", 14)},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got, err := renderTemplate(t, tt.tmpl, tt.data)
// 			require.NoError(t, err)
// 			require.Equal(t, filepath.FromSlash(tt.want), got)
// 		})
// 	}
// }

// func TestTemplate_Rejects(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		tmpl string
// 	}{
// 		{"empty", ""},
// 		{"only spaces", "   "},
// 		{"parent dir", "../{title}"},
// 		{"parent dir in the middle", "{channel}/../../{id}"},
// 		{"absolute path", "/home/me/{title}"},
// 		{"ends with extension mp4", "{title}.mp4"},
// 		{"ends with extension ts", "{id}.ts"},
// 		{"no filename, only a folder", "{channel}/"},
// 		{"empty path segment", "{channel}//{id}"},
// 		{"unknown placeholder", "{name}_{id}"},
// 		{"unclosed brace", "{title_{id}"},
// 		{"stray closing brace", "title}_{id}"},
// 		{"empty placeholder", "{}_{id}"},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			_, err := renderTemplate(t, tt.tmpl, vodMeta)
// 			require.Error(t, err)
// 		})
// 	}
// }

// func TestTemplate_MissingMediaInfo(t *testing.T) {
// 	u := unit.New(vodMeta.ID)
// 	require.NoError(t, u.Error)

// 	_, err := newTemplateDownloader("{date}_{title}_{id}").ParseFilenameTemplate(u)
// 	require.Error(t, err)
// }
