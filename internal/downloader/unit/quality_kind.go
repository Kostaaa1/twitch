package unit

import (
	"fmt"
	"strings"
)

type QualityKind int

const (
	Quality1440p60 QualityKind = iota
	Quality1080p60
	Quality720p60
	Quality480p30
	Quality360p30
	Quality160p30
	QualityAudioOnly
)

func (qt QualityKind) Height() int {
	switch qt {
	case Quality1440p60:
		return 1440
	case Quality1080p60:
		return 1080
	case Quality720p60:
		return 720
	case Quality480p30:
		return 480
	case Quality360p30:
		return 360
	case Quality160p30:
		return 160
	default:
		return -1
	}
}

func (qt QualityKind) String() string {
	switch qt {
	case Quality1440p60:
		return "1440p60"
	case Quality1080p60:
		return "1080p60"
	case Quality720p60:
		return "720p60"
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
	if q == "" {
		return Quality1440p60, nil
	}
	switch {
	case strings.HasPrefix(q, "1440"):
		return Quality1440p60, nil
	case strings.HasPrefix(q, "1080"):
		return Quality1080p60, nil
	case strings.HasPrefix(q, "720"):
		return Quality720p60, nil
	case strings.HasPrefix(q, "480"):
		return Quality480p30, nil
	case strings.HasPrefix(q, "360"):
		return Quality360p30, nil
	case strings.HasPrefix(q, "160"):
		return Quality160p30, nil
	case strings.HasPrefix(q, "audio"):
		return QualityAudioOnly, nil
	default:
		return 0, fmt.Errorf("invalid quality was provided: %s", q)
	}
}
