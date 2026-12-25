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
	pathparts := strings.Split(strings.Trim(url.Path, "/"), "/")
	if len(pathparts) == 0 {
		return errors.New("")
	}

	if len(pathparts) == 3 {
		u.Target.ChannelName = pathparts[0]
	}

	if ok := u.detectKind(path.Base(url.Path)); !ok {
		return errors.New("failed to discover kind")
	}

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
	ext := path.Ext(url.Path)
	urlpath := url.Path

	if ext != "" && ext != ".m3u8" {
		return fmt.Errorf("invalid usher URL: expected a .m3u8 playlist: %s", urlpath)
	}

	pp := strings.Split(strings.Trim(urlpath, "/"), "/")
	if len(pp) < 2 {
		return fmt.Errorf("invalid usher URL: path too short: %s", urlpath)
	}

	filename := strings.TrimSuffix(path.Base(urlpath), ext)
	if len(filename) == 0 {
		return fmt.Errorf("invalid usher URL: missing VOD ID or channel name: %s", urlpath)
	}

	switch pp[0] {
	case "api":
		u.Kind = KindLivestream
		u.Target.ChannelName = filename
		u.Target.MasterPlaylist = url.String()
	case "vod":
		u.Kind = KindVOD
		u.Target.VodID = filename
		u.Target.MasterPlaylist = url.String()
	default:
		return fmt.Errorf("invalid usher URL: expected /vod/... or /api/.../hls/..., got: %s", urlpath)
	}

	return nil
}

func parseMediaPlaylistURL(u *Unit, url *url.URL) error {
	ext := path.Ext(url.Path)
	base := path.Base(url.Path)
	urlpath, host := url.Path, url.Host

	if ext != "" && ext != ".m3u8" {
		return fmt.Errorf("invalid playlist URL: expected a .m3u8 playlist: %s", urlpath)
	}

	switch {
	case strings.HasSuffix(host, ".ttvnw.net"):
		u.Target.MediaPlaylist = url.String()
		u.Kind = KindLivestream
	case strings.HasSuffix(host, ".cloudfront.net"):
		urlpathparts := strings.Split(strings.Trim(urlpath, "/"), "/")
		if len(urlpathparts) < 2 {
			return errors.New("")
		}

		if strings.HasPrefix(base, "highlight-") {
			u.Target.VodID = strings.TrimSuffix(strings.TrimPrefix(base, "highlight-"), ext)
		}

		switch len(urlpathparts) {
		case 3:
			folderParts := strings.Split(urlpathparts[0], "_")
			if len(folderParts) < 2 {
				return errors.New("")
			}
			u.Target.ChannelName = folderParts[1]
		case 4:
			folderParts := strings.Split(urlpathparts[1], "_")
			if len(folderParts) < 2 {
				return errors.New("")
			}
			u.Target.ChannelName = folderParts[0]
		case 5:
			u.Target.ChannelName = urlpathparts[0]
			u.Target.VodID = urlpathparts[1]
		}

		u.Target.MediaPlaylist = url.String()
		u.Kind = KindVOD
	default:
		return fmt.Errorf("unsupported URL host: %s (expected twitch.tv, usher.ttvnw.net, *.ttvnw.net or *.cloudfront.net)", url.Host)
	}

	return nil
}

func (u *Unit) parseURL(url *url.URL) error {
	host := url.Host
	// ext := path.Ext(url.Path)
	// base := path.Base(url.Path)
	// urlpath, host := url.Path, url.Host

	// if ext != "" && ext != ".m3u8" {
	// 	return fmt.Errorf("invalid playlist URL: expected a .m3u8 playlist: %s", urlpath)
	// }

	switch {
	case strings.HasSuffix(host, "twitch.tv"):
		return parseTwitchURL(u, url)
	case strings.HasSuffix(host, "usher.ttvnw.net"):
		return parseUsherURL(u, url)
	default:
		return parseMediaPlaylistURL(u, url)
	}
}
