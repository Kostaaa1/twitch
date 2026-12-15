package unit

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"
)

func parseTwitchURL(u *Unit, url *url.URL) error {
	if !strings.Contains(url.Hostname(), "twitch.tv") {
		return errors.New("'twitch.tv' missing from the URL")
	}
	u.Target = path.Base(url.Path)
	if u.Start == 0 {
		if t := url.Query().Get("t"); t != "" {
			s, err := time.ParseDuration(t)
			if err != nil {
				return err
			}
			u.Start = s
		}
	}
	return nil
}

func parseUsherURL(u *Unit, url *url.URL) error {
	urlstr := url.String()
	ext := path.Ext(url.Path)
	path := url.Path

	if ext != "" && ext != ".m3u8" {
		return fmt.Errorf("invalid usher URL: expected a .m3u8 playlist: %s", path)
	}

	pp := strings.Split(strings.Trim(path, "/"), "/")
	if len(pp) < 2 {
		return fmt.Errorf("invalid usher URL: path too short: %s", path)
	}

	value := strings.TrimSuffix(pp[len(pp)-1], ".m3u8")
	if len(value) == 0 {
		return fmt.Errorf("invalid usher URL: missing VOD ID or channel name: %s", path)
	}

	switch pp[0] {
	case "api":
		u.Target = value
		u.Kind = KindLivestream
		u.MasterPlaylistURL = urlstr
	case "vod":
		u.Target = value
		u.Kind = KindVOD
		u.MasterPlaylistURL = urlstr
	default:
		return fmt.Errorf("invalid usher URL: expected /vod/... or /api/.../hls/..., got: %s", path)
	}

	return nil
}

func parseMediaPlaylistURL(u *Unit, url *url.URL) error {
	ext := path.Ext(url.Path)
	path, host := url.Path, url.Host

	if ext != "" && ext != ".m3u8" {
		return fmt.Errorf("invalid playlist URL: expected a .m3u8 playlist: %s", path)
	}

	switch {
	case strings.HasSuffix(host, ".playlist.ttvnw.net"):
		u.MediaPlaylistURL = url.String()
		u.Kind = KindLivestream
	case strings.HasSuffix(host, ".cloudfront.net"):
		pp := strings.Split(strings.Trim(path, "/"), "/")
		if len(pp) < 2 {
			return errors.New("")
		}

		dataparts := strings.Split(pp[0], "_")
		if len(dataparts) < 2 {
			return errors.New("")
		}

		u.Target = dataparts[1]
		u.MediaPlaylistURL = url.String()
		u.Kind = KindVOD
	default:
		return fmt.Errorf("unsupported URL host: %s (expected twitch.tv, usher.ttvnw.net, *.playlist.ttvnw.net or *.cloudfront.net)", url.Host)
	}

	return nil
}

func (u *Unit) parseURL(url *url.URL) error {
	host := url.Host
	switch {
	case host == "twitch.tv" || strings.HasSuffix(host, "twitch.tv"):
		return parseTwitchURL(u, url)
	case host == "usher.ttvnw.net" || strings.HasSuffix(host, "usher.ttvnw.net"):
		return parseUsherURL(u, url)
	default:
		return parseMediaPlaylistURL(u, url)
	}
}
