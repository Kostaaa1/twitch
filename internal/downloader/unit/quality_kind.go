package unit

import (
	"fmt"
	"strings"

	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
)

var (
	qualities = []string{
		"best",
		"1440p60",
		"1080p60",
		"720p60",
		"720p30",
		"480p30",
		"audio",
		"360p30",
		"160p30",
		"worst",
	}
)

type QualityKind int

const (
	Quality1440p60 QualityKind = iota
	Quality1080p60
	Quality1080p30
	Quality720p60
	Quality720p30
	Quality480p30
	Quality360p30
	Quality160p30
	QualityAudioOnly
)

func (qt QualityKind) FPS() int {
	switch qt {
	case Quality1440p60, Quality1080p60, Quality720p60:
		return 60
	default:
		return 30
	}
}

func (qt QualityKind) String() string {
	switch qt {
	case Quality1440p60:
		return "1440p60"
	case Quality1080p60:
		return "1080p60"
	case Quality1080p30:
		return "1080p30"
	case Quality720p60:
		return "720p60"
	case Quality720p30:
		return "720p30"
	case Quality480p30:
		return "480p30"
	case Quality360p30:
		return "360p30"
	case Quality160p30:
		return "160p30"
	case QualityAudioOnly:
		return "audio"
	default:
		return ""
	}
}

func ParseQuality(q string) (QualityKind, error) {
	switch {
	case q == "best" || strings.HasPrefix(q, "1440"):
		return Quality1440p60, nil
	case strings.HasPrefix(q, "1080p30"):
		return Quality1080p30, nil
	case strings.HasPrefix(q, "1080"):
		return Quality1080p60, nil
	case strings.HasPrefix(q, "720"):
		return Quality720p60, nil
	case strings.HasPrefix(q, "480"):
		return Quality480p30, nil
	case strings.HasPrefix(q, "360"):
		return Quality360p30, nil
	case q == "worst" || strings.HasPrefix(q, "160"):
		return Quality160p30, nil
	case strings.HasPrefix(q, "audio"):
		return QualityAudioOnly, nil
	default:
		return 0, fmt.Errorf("invalid quality was provided: %s. valid are: %s", q, strings.Join(qualities, ", "))
	}
}

func DiscoverQuality(videoQualities []gql.VideoQuality, quality string) string {
	if quality == "best" {
		return videoQualities[0].SourceURL
	}
	if quality == "worst" {
		return videoQualities[len(videoQualities)-1].SourceURL
	}

	for _, q := range videoQualities {
		if strings.HasPrefix(quality, q.Quality) || strings.HasPrefix(q.Quality, quality) {
			return q.SourceURL
		}
	}

	id := -1
	for i, val := range qualities {
		if val == quality {
			id = i
		}
	}

	if id > 0 {
		return DiscoverQuality(videoQualities, qualities[id-1])
	} else {
		return DiscoverQuality(videoQualities, qualities[id+1])
	}
}
