package unit

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Kostaaa1/twitch/internal/fileutil"
	"github.com/google/uuid"
)

const (
	maxUnmuteFailStreak int32 = 40
)

type Unit struct {
	ID               uuid.UUID
	Target           string
	Kind             MediaKind
	Quality          QualityKind
	Start            time.Duration
	End              time.Duration
	UnmuteFailStreak atomic.Int32

	// masterPlaylistURL *string
	// mediaPlaylistURL  *string

	w   io.Writer
	dir string
}

func (u *Unit) Dir() string {
	return u.dir
}

func (u *Unit) parseTwitchURL(url *url.URL) error {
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

func (u *Unit) Writer() io.Writer     { return u.w }
func (u *Unit) SetWriter(w io.Writer) { u.w = w }

type unitOption func(*Unit) error

func WithWriter(w io.Writer) unitOption {
	return func(u *Unit) error {
		u.w = w
		return nil
	}
}

func WithPath(dir string) unitOption {
	return func(u *Unit) error {
		if dir == "" {
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			u.dir = dir
			return nil
		}

		if err := fileutil.ValidatePath(dir); err != nil {
			return err
		}
		u.dir = dir

		return nil
	}
}

func validateStartEnd(start, end time.Duration) error {
	if start < 0 {
		return fmt.Errorf("invalid start time: %v must not be negative", start)
	}
	if end < 0 {
		return fmt.Errorf("invalid end time: %v must not be negative", end)
	}
	if end != 0 && start >= end {
		return fmt.Errorf("invalid time range: start (%v) must be before end (%v)", start, end)
	}
	return nil
}

func WithTimestamps(start, end time.Duration) unitOption {
	return func(u *Unit) error {
		if u.Kind != KindVOD {
			return nil
		}
		if err := validateStartEnd(start, end); err != nil {
			return err
		}
		if start != 0 {
			u.Start = start
		}
		if end != 0 {
			u.End = end
		}
		return nil
	}
}

func WithQuality(q string) unitOption {
	return func(u *Unit) error {
		q, err := ParseQuality(q)
		if err != nil {
			return err
		}
		u.Quality = q
		return nil
	}
}

func New(input string, opts ...unitOption) (*Unit, error) {
	u := &Unit{ID: uuid.New()}

	if input == "" {
		return nil, errors.New("missing input: please provide input (clip slug | vod id | channel name to record livestream)")
	}

	parsedURL, err := url.ParseRequestURI(input)
	if err != nil {
		u.Target = input
	} else {
		if err := u.parseTwitchURL(parsedURL); err != nil {
			return nil, err
		}
	}

	u.Kind = discoverUnitKind(u.Target)

	for _, opt := range opts {
		if err := opt(u); err != nil {
			return nil, err
		}
	}

	return u, nil
}

// TODO: this should be removed
func (u *Unit) Label() (label string) {
	label = u.Target
	if file, ok := u.w.(*os.File); ok {
		_, label = filepath.Split(file.Name())
	}
	return
}

func (u *Unit) parseURL(url *url.URL) error {
	fmt.Println("URL HOST:", url.Host)
	fmt.Println("URL:", url)

	switch url.Host {
	case "twitch":
		return u.parseTwitchURL(url)
	case "usher":
		// its master playlist
		// if path starts with /vod
		// 	- its vod - parse id and fetch/parse related data
		// if path starts with /hls
		// 	- its livestream - parse channel naem and fetch/parse related data
		// else
		// 	retject
	default:
		// if
		// .playlist.ttvnw.net
		// - stream playlist
		// else if .cloudfront.net
		// - vod  playlist
		// else
		// invalid url = reject
	}

	return nil
}

// master vod
// https://usher.ttvnw.net/vod/v2/2955484406.m3u8?acmb=eyJBcHBWZXJzaW9uIjoiNmZkYjYwYjEtOTZmNS00ZTFhLTk3ZDgtYmQyMTdmYzE2M2IyIiwiQ2xpZW50QXBwIjoidHdpbGlnaHQiLCJVUkwiOiJodHRwczovL3d3dy50d2l0Y2gudHYvdmlkZW9zLzI5NTU0ODQ0MDYiLCJWb2RJZCI6IjI5NTU0ODQ0MDYifQ==&allow_source=true&browser_family=firefox&browser_version=161.0&cdm=wv&device_manufacturer=Apple&device_model=Macintosh&enable_score=true&include_unavailable=true&lang=en&os_name=macOS&os_version=10.15&p=534775&platform=web&play_session_id=f4c82f94b1ab45bfa9f86a298006ade4&player_backend=mediaplayer&player_version=1.60.0-rc.1&playlist_include_framerate=true&reassignments_supported=true&sig=79289f4759cad4387e4e73b4459dfc4228a4f94a&supported_codecs=av1,h265,h264&token={"authorization":{"forbidden":false,"reason":""},"chansub":{"restricted_bitrates":[]},"device_id":"47d8406c32a84114bf885015f55d303e","expires":1797068410,"https_required":true,"privileged":false,"user_id":972597583,"version":3,"vod_id":2955484406,"maximum_resolution":"ULTRA_HD","maximum_video_bitrate_kbps":12500,"maximum_resolution_reasons":{},"maximum_video_bitrate_kbps_reasons":["AUTHZ_DISALLOWED_BITRATE"],"channel_name":"ohnepixel","is_dvr":true,"platform":"web"}&transcode_mode=cbr_v1
// https://usher.ttvnw.net/api/v2/channel/hls/ohnepixel.m3u8?acmb=eyJBcHBWZXJzaW9uIjoiNmZkYjYwYjEtOTZmNS00ZTFhLTk3ZDgtYmQyMTdmYzE2M2IyIiwiQ2xpZW50QXBwIjoidHdpbGlnaHQiLCJVUkwiOiJodHRwczovL3d3dy50d2l0Y2gudHYvb2huZXBpeGVsIn0%3D&allow_source=true&browser_family=firefox&browser_version=161.0&cdm=wv&device_manufacturer=Apple&device_model=Macintosh&enable_score=true&fast_bread=true&include_unavailable=true&lang=en&os_name=macOS&os_version=10.15&p=7078141&platform=web&play_session_id=7587c44ac8a448e18860bfad0fea0d50&player_backend=mediaplayer&player_version=1.60.0-rc.1&playlist_include_framerate=true&reassignments_supported=true&sig=84a78ebb8d65c7ba055875e1c5e3c8b8121e38bf&supported_codecs=av1,h265,h264&token=%7B%22adblock%22%3Afalse%2C%22authorization%22%3A%7B%22forbidden%22%3Afalse%2C%22reason%22%3A%22%22%7D%2C%22blackout_enabled%22%3Afalse%2C%22channel%22%3A%22ohnepixel%22%2C%22channel_id%22%3A43683025%2C%22chansub%22%3A%7B%22restricted_bitrates%22%3A%5B%5D%2C%22view_until%22%3A1924905600%7D%2C%22ci_gb%22%3Afalse%2C%22geoblock_reason%22%3A%22%22%2C%22device_id%22%3A%2247d8406c32a84114bf885015f55d303e%22%2C%22expires%22%3A1796996969%2C%22extended_history_allowed%22%3Afalse%2C%22game%22%3A%22%22%2C%22hide_ads%22%3Afalse%2C%22https_required%22%3Atrue%2C%22mature%22%3Afalse%2C%22notification_id%22%3Anull%2C%22partner%22%3Afalse%2C%22platform%22%3A%22web%22%2C%22player_type%22%3A%22site%22%2C%22private%22%3A%7B%22allowed_to_view%22%3Atrue%7D%2C%22privileged%22%3Afalse%2C%22role%22%3A%22%22%2C%22server_ads%22%3Atrue%2C%22show_ads%22%3Atrue%2C%22subscriber%22%3Afalse%2C%22turbo%22%3Afalse%2C%22user_id%22%3A972597583%2C%22user_ip%22%3A%2263.245.219.40%22%2C%22version%22%3A3%2C%22maximum_resolution%22%3A%22ULTRA_HD%22%2C%22maximum_video_bitrate_kbps%22%3A12500%2C%22maximum_resolution_reasons%22%3A%7B%7D%2C%22maximum_video_bitrate_kbps_reasons%22%3A%5B%22AUTHZ_DISALLOWED_BITRATE%22%5D%7D&transcode_mode=cbr_v1

// https://euc13.playlist.ttvnw.net/v1/playlist/CoAIvmSont0LnG8aqNih8GmAb4SNmrdpyn4kuY_xgSOBawhS25pofcJHlzaWgR71zelTp7ZFH5JV_LIrDVTc_pxabzLU_6XhJ6lirRK04OGI_RwF3iSpJU8uZT8O4C3ZMb55jn14l5EwIFY1Oc978k35Xg8gCahPIhWB0VPJy8xZjWUQfoZQNbnnRYFSf8EQdtq-9hZqIOcIKV5aP6D5H6yPhSkfdqc1Nxw2m8gLgXAI8Ddqd7akeyW45BGVeN-twA5fJbyl8XW06qZDhkP5crQaVpc_G4fhkJ7amhK-472c9SNoAPgO-QtTj4Q2drv-3ghiroLqRtk7yBSA8o54VCvsG9nKoMVCe9OnkrfVXJoOx0WTFwGsuK5eVSi2HyvH5DkeAAjCS5V0gGPIMBVHdbm3UiCuGOHUitMjmAJtW7sG_hqE1JZhqkvzTmURX3NnHrIKzWkiIPGdSidHBxfRilI1I5fW4MpeJLHzizDPqLYpxZ8iGiBaEvUSALHwa6nYqyiCRNIGLt8ajsPMgLIEQbOUspJRAhU3ssSUUk4aiGMu0XbdW5_7cekhMUYW7QLLLfW_gMpPEVEwRyf9_xl88May3tRxh15j1PafOfTKJXkWpSvrJM0MWINsbcA6E5n_VzrjSfR353LMKGzSPW0YHRTt_wz6m5pMVOaNX1nYoMbFFMHlnghZaxSg-hjSqO4H5oOQdZimlKogJoHOeSRyoP2b1idchQfbSXaZ8WebZBPWLBG-aU4I4W1oUY0x6fqpDiLz45QeFYL7fBOl3BpLBr5dtnkonBCFiKAzQ8AbPUEmvSBxrt1lDAkV6frx3fDqFy0nVKRZQC7K5wILqC3QpTf7gLF7S1JOb1LORSpt_NED3giSFRJIx5a4isJy8VuSqrkFcnaCmqBUDy85R9JTCNJnKVPSrGLKEODtwlDGgIMkB_f2HhXC2bw_vNB7f6-mlHz2Z57IJp2EKNBGmo-G6FPNfMY1cTqE06WmMQXC-uybToKJeyK3zlaUShrizuD6ArjrpOprhLMFmIDoj5mEtFgX-gff0hp8GbDFvDBPcSL9nIKya0_kBZBr8oPZGripFpStMA3nimLYNX65iJmedMV3bSGFzNBx9hsyx9v45qOR4qP4l7BH1o4AIelrjliMhMNjN2lzTEHLhOKMWG9ZMbihV30GWCKqmAYHhgwPbY91q96G7SKcpkkcnJ5C82vn398d71u07HXNRXnjon5cyz1nUiS50oiHFp1I3Ed5OVAsp9Su6bjxjBllGn6WPRyXvRCgD6Kd64cjSCgHsO3u78887Eu309CDojTmhjQzW_kZhJpj5wkrY8invWAAMxOX9kP2MKHBz_uHE0Mcs1fTcJNt3xoMtY2bhe4ChFTPlX_6IAEqCWV1LXdlc3QtMjDjEA.m3u8

// vod media m3u8
// https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/chunked/index-dvr.m3u8
// https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/chunked/index-dvr.m3u8
// https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/chunked/index-dvr.m3u8

// livestream media m3u8
// https://euc13.playlist.ttvnw.net/v1/playlist/CqwILRRM9ma9NOHAoBMzqowi7gR2OnSLk13PxPa9Rceh8RRz0EzQgMLVUuZrZ9ViQKl3MTkEXEyiLSBrYsPGZX7vXNxrC2A8ve648YUjIVy1GTsGB-0HAsc3oWRQwsaiWhRIFPoeSzVh1tkMKWKbgJTVsYsBiUsfCTqsVDP_Xnr_hU4NR1TNfn7Qe_iitUzzBQ_qtcyUMbz6RO6eOx4fsm08VxotIAdSBriLkgnpW6q065m6kfmyOrA5FtM4XrFrFd2q5NcWF1MRYTcZapuqjCmIZOZbS5--gm_jdtnkNwtOj-gRbv825vhSSYECi7P98nF09EnmnDAti3uMEvrSXcJd7oy_5Ah4YTvGgOMd9FSlth8kQ1aHEllsOJY11-mtTFt3xdodT7PNDLEdvjcfReYd14XBhe8wgOhEOPP4LPVe-f9QQDkc2acv0bPjFWXkeZTzPOnRRNZ86S880EJ1SCnyciPeNmUl-6ghh9VpUHXXyCqcSmgFESHgO63wK4tuovIEQz_r5z8LswKUczYh5XjABBY8gcOi7tF-OLxSzWt0mCYUJKJEyOGIuQO4d2qUGZxkbAMiJVS2UqCQUqlHiMHzIAoNu-tBy3eejN3SrwzC6tGlB_9TgJ7itvLSZ5ixtjchK28iFW0UXuv38p9RGVwAdc61YKkjwJsayZZGvcfW6EtrndiEXakP2GbI_iZqbWR3YeLKTcRcfh_TnLy6d6tJemn0idsRfifb80UpdetpiYoZibN7hoLUvBEopqxTUDg9nfhyng0OZeoFV1wQ6f6SszqdI2q67hmGytVXECHHkfDLDoPTAlUo4KU5XvjkhumZ6cONRgKDUlRdlFlMK237QJSpxbyOI9eMMnjjT0bmjgxfkEhhn_AviJ1xBeBD2cSyn-6knUQx_p7fx_lVBxobH8p6yrjHjOuU6vGDJNcRHpAm1A_7A5PteskNYZE__9-NIjo249MV5GuPvc1viKMqe94mYH77FFxrIm1O45nKE1UIURkTNE1quc7jiOaIUlxEFout4OsoAguqTb0UghumXnBx5kqWOGf0lP7gV4gs9UtbvOPyk4GUm0WJkx12CsRH3gQUtUTV1U4BEy1BignXapSHGx3yttcLL1u05139TIn-_umkef38zIblyadypitFmk_wuKQq8-ukFws9CQF38U10UJ9j5kCQuFWzYiFwdPDtXb4XguPs429wYxBDU9Wr5tLvpOqo2lYmHSo2VPcaiU-fVlAIzbPMtNI6BaV7R7-Eut5plLuWMBPRrbd23ITNm3yrCDzv1PVSabquOev7Vf2Naa4zls_EsCgFLAM6dGnyUF2fPpYqn7cwu6WGwvDWPHAYYskQaoziUIIDaBha8lAL0EvmZbjPcGooeX4BMitYGljcCw8ufpgUXCe4TykPb39aPR1P1G_CuUJrGgwVtFiNXWSOuh_v4ocgASoJZXUtd2VzdC0yMOMQ.m3u8
