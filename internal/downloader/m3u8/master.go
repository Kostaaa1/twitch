package m3u8

import (
	"fmt"
	"strconv"
	"strings"
)

type MasterPlaylist struct {
	Origin          string
	B               bool
	Region          string
	UserIP          string
	ServingID       string
	Cluster         string
	UserCountry     string
	Source          string
	ManifestCluster string
	Lists           []*VariantPlaylist
	Serialized      string
}

func Master(fetchedPlaylist []byte) (*MasterPlaylist, error) {
	master := &MasterPlaylist{Serialized: string(fetchedPlaylist)}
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
		if strings.HasPrefix(line, "#EXT-X-TWITCH-INFO:") {
			m.parseLineInfo(line)
		}
		if strings.HasPrefix(line, "#EXT-X-STREAM-INF:") {
			list, err := parseVariantPlaylist(line, lines[i+1])
			if err != nil {
				return err
			}
			m.Lists = append(m.Lists, list)
			if i >= len(lines) {
				break
			}
		}
	}
	return nil
}

func (playlist *MasterPlaylist) VariantPlaylistByQuality(quality string) (*VariantPlaylist, error) {
	if quality == "best" {
		return playlist.Lists[0], nil
	}
	if quality == "worst" {
		return playlist.Lists[len(playlist.Lists)-1], nil
	}
	for _, list := range playlist.Lists {
		if strings.HasPrefix(list.StableVariantID, quality) {
			return list, nil
		}
	}
	if len(playlist.Lists) > 0 {
		return playlist.Lists[0], nil
	}
	return nil, fmt.Errorf("error: quality not found in master.m3u8: %s", quality)
}
