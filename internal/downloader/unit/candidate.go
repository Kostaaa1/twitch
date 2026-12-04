package unit

import (
	"path"
	"path/filepath"
	"strings"
)

func withSegmentSuffix(segURL, replacer string) string {
	parts := strings.Split(segURL, "/")
	filename := parts[len(parts)-1]

	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	if i := strings.IndexByte(name, '-'); i >= 0 {
		name = name[:i]
	}

	parts[len(parts)-1] = name + replacer + ext
	return strings.Join(parts, "/")
}

func segmentSuffix(segURL string) string {
	_, filename := filepath.Split(segURL)

	name, found := strings.CutSuffix(filename, path.Ext(filename))
	if !found {
		panic("assert: must find the extension")
	}

	parts := strings.Split(name, "-")
	if len(parts) == 1 {
		return ""
	}

	return "-" + parts[1]
}

// candidates for fetching
// when downloading VODs, segments can be muted due to DMCA compyright enforcment
// if vod is for recent stream, and playlist contains
func (u *Unit) Candidates(segURL string) ([]string, bool) {
	candidates := make([]string, 0)

	recovering := u.Type == KindVOD &&
		u.UnmuteFailStreak.Load() <= maxUnmuteFailStreak &&
		segmentSuffix(segURL) == "-muted"

	if recovering {
		candidates = append(candidates, withSegmentSuffix(segURL, "-unmuted"))
		candidates = append(candidates, withSegmentSuffix(segURL, ""))
	}

	candidates = append(candidates, segURL)

	return candidates, recovering
}
