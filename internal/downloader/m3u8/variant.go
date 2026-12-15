package m3u8

import (
	"fmt"
	"strconv"
	"strings"
)

// #EXT-X-STREAM-INF:BANDWIDTH=249233,CODECS="avc1.4D400C,mp4a.40.2",RESOLUTION=284x160,FRAME-RATE=30.000,STABLE-VARIANT-ID="160p30",IVS-NAME="160p",IVS-VARIANT-SOURCE="transcode
type VariantPlaylist struct {
	Bandwidth        string
	Codecs           string
	StableVariantID  string
	IvsName          string
	IvsVariantSource string
	FrameRate        string
	SourceURL        string
	Height           int
	// Width            int
	Resolution string
}

func parseVariantPlaylist(line, url string) (*VariantPlaylist, error) {
	var variant VariantPlaylist
	variant.SourceURL = url

	line = strings.TrimPrefix(line, "#EXT-X-STREAM-INF:")
	params := strings.Split(line, ",")

	for _, param := range params {
		kv := strings.SplitN(param, "=", 2)
		if len(kv) != 2 {
			continue
		}

		key := strings.TrimSpace(kv[0])
		value := strings.TrimSpace(kv[1])

		switch key {
		case "BANDWIDTH":
			variant.Bandwidth = value
		case "CODECS":
			codecs, _ := strconv.Unquote(value)
			variant.Codecs = codecs
		case "RESOLUTION":
			variant.Resolution = value
		case "IVS-NAME":
			variant.IvsName, _ = strconv.Unquote(value)
		case "IVS-VARIANT-SOURCE":
			value, _ := strconv.Unquote(value)
			variant.IvsVariantSource = value
		case "STABLE-VARIANT-ID":
			value, _ := strconv.Unquote(value)
			variant.StableVariantID = value
		case "VIDEO":
			value, _ := strconv.Unquote(value)
			variant.StableVariantID = value
		case "FRAME-RATE":
			variant.FrameRate = value
		}
	}

	var w, h int
	if _, err := fmt.Sscanf(variant.Resolution, "%dx%d", &w, &h); err == nil {
		variant.Height = min(w, h)
	}

	if variant.StableVariantID == "" {
		return nil, fmt.Errorf("variant has no STABLE-VARIANT-ID or VIDEO: %s", line)
	}

	return &variant, nil
}
