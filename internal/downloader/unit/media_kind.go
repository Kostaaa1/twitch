package unit

import (
	"fmt"
)

type MediaKind int

const (
	KindUnknown MediaKind = iota
	KindClip
	KindVOD
	KindLivestream
)

func (v MediaKind) String() string {
	switch v {
	case KindClip:
		return "clip"
	case KindVOD:
		return "video"
	case KindLivestream:
		return "stream"
	default:
		return fmt.Sprintf("Unknown (%d)", v)
	}
}

// func discoverUnitKind(input string) MediaKind {
// 	if _, parseErr := strconv.ParseInt(input, 10, 64); parseErr == nil {
// 		return KindVOD
// 	}
// 	if len(input) <= 25 && strings.ToLower(input) == input {
// 		return KindLivestream
// 	}
// 	if len(input) >= 25 {
// 		return KindClip
// 	}
// 	return KindUnknown
// }
