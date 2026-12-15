package m3u8

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Kostaaa1/twitch/internal/downloader/unit"
)

type MasterPlaylist struct {
	Origin          string
	B               bool
	Region          string
	UserIP          string
	ServingID       string
	Cluster         string
	UserCountry     string
	ManifestCluster string
	Lists           []*VariantPlaylist
	Serialized      string
	SourceURL       string
}

func Master(sourceURL string, fetchedPlaylist []byte) (*MasterPlaylist, error) {
	master := &MasterPlaylist{
		SourceURL:  sourceURL,
		Serialized: string(fetchedPlaylist),
	}
	if err := master.parse(); err != nil {
		return nil, err
	}
	return master, nil
}

func (m *MasterPlaylist) parseLineInfo(line string) {
	t := strings.Split(line, ":")[1]
	kv := strings.Split(t, ",")

	for _, pair := range kv {
		parts := strings.Split(pair, "=")
		key := parts[0]
		value, err := strconv.Unquote(parts[1])
		if err != nil {
			continue
		}

		switch key {
		case "ORIGIN":
			m.Origin = value
		case "B":
			b, _ := strconv.ParseBool(value)
			m.B = b
		case "REGION":
			m.Region = value
		case "USER-IP":
			m.UserIP = value
		case "SERVING-ID":
			m.ServingID = value
		case "CLUSTER":
			m.Cluster = value
		case "USER-COUNTRY":
			m.Cluster = value
		case "MANIFEST-CLUSTER":
			m.ManifestCluster = value
		}
	}
}

func (m *MasterPlaylist) parse() error {
	lines := strings.Split(m.Serialized, "\n")

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		switch {
		case strings.HasPrefix(line, "#EXT-X-TWITCH-INFO:"):
			m.parseLineInfo(line)
		case strings.HasPrefix(line, "#EXT-X-MEDIA"):
		case strings.HasPrefix(line, "#EXT-X-STREAM-INF:"):
			list, err := parseVariantPlaylist(line, lines[i+1])
			if err != nil {
				return err
			}
			m.Lists = append(m.Lists, list)
		}
	}

	return nil
}

func (playlist *MasterPlaylist) VariantPlaylistByQuality(quality unit.QualityKind) (*VariantPlaylist, error) {
	if quality == unit.QualityAudioOnly {
		for i := len(playlist.Lists) - 1; i >= 0; i-- {
			list := playlist.Lists[i]
			if list.StableVariantID == "audio_only" {
				return list, nil
			}
		}
		return nil, fmt.Errorf("audio playlist not found for master: %s", playlist.SourceURL)
	}

	var last *VariantPlaylist
	for _, list := range playlist.Lists {
		if list.Height == 0 {
			continue
		}
		if list.Height <= quality.Height() {
			return list, nil
		}
		last = list
	}

	if last == nil {
		return nil, fmt.Errorf("error: quality not found in master.m3u8: %s", quality)
	}

	return last, nil
}
