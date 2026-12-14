package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type testCase struct {
	input           string
	inputQuality    string
	expectedTarget  string
	expectedQuality QualityKind
	expectedKind    MediaKind
	expectStart     bool
}

func TestUnits(t *testing.T) {
	t.Parallel()

	testCases := []testCase{
		{
			input:           "https://www.twitch.tv/stableronaldo",
			inputQuality:    "",
			expectedTarget:  "stableronaldo",
			expectedKind:    KindLivestream,
			expectedQuality: Quality1080p60,
		},
		{
			input:          "https://www.twitch.tv/mizkif/clip/BombasticAgitatedGazelleCoolStoryBob-6eoUuzyD75YH7Ycc?filter=clips&range=7d&sort=time",
			expectedTarget: "BombasticAgitatedGazelleCoolStoryBob-6eoUuzyD75YH7Ycc",
			expectedKind:   KindClip,
		},
		{
			input:           "https://www.twitch.tv/videos/2587289805?filter=archives&sort=time",
			expectedTarget:  "2587289805",
			expectedKind:    KindVOD,
			inputQuality:    "160p60",
			expectedQuality: Quality160p30,
		},
		{
			input:          "https://www.twitch.tv/videos/2587289805?t=6h50m30s",
			expectedTarget: "2587289805",
			expectStart:    true,
			expectedKind:   KindVOD,
		},
	}

	for _, tc := range testCases {
		var opts []unitOption
		if tc.inputQuality != "" {
			opts = append(opts, WithQuality(tc.inputQuality))
		}

		unit, err := New(tc.input, opts...)
		require.NoError(t, err)
		require.Equal(t, tc.expectedTarget, unit.Target)
		require.Equal(t, tc.expectedKind, unit.Kind)

		if tc.inputQuality != "" {
			require.Equal(t, tc.expectedQuality, unit.Quality)
		} else {
			require.Equal(t, Quality1080p60, unit.Quality)
		}

		if tc.expectStart {
			require.NotZero(t, unit.Start)
		} else {
			require.Zero(t, unit.Start)
		}
	}
}

const (
	vodMasterURL     = `https://usher.ttvnw.net/vod/v2/2955484406.m3u8?allow_source=true&sig=fakesig&supported_codecs=av1,h265,h264&token={"vod_id":2955484406,"channel_name":"ohnepixel"}&transcode_mode=cbr_v1`
	vodMasterOldURL  = `https://usher.ttvnw.net/vod/2955484406?allow_source=true&nauth=faketoken&nauthsig=fakesig`
	liveMasterURL    = `https://usher.ttvnw.net/api/v2/channel/hls/ohnepixel.m3u8?allow_source=true&sig=fakesig&token=%7B%22channel%22%3A%22ohnepixel%22%7D`
	liveMasterOldURL = `https://usher.ttvnw.net/api/channel/hls/ohnepixel.m3u8?allow_source=true&sig=fakesig&token=faketoken`
	vodMediaURL      = `https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/chunked/index-dvr.m3u8`
	vodMedia720URL   = `https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/720p60/index-dvr.m3u8`
	liveMediaURL     = `https://euc13.playlist.ttvnw.net/v1/playlist/CqwILRRMfakeplaylistid9ma9NOHAoBMzqowi7gR2OnSLk13PxPa9Rceh8RRz0EzQ.m3u8`
)

func TestUnits_PlaylistURL(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		kind   MediaKind
		target string // only checked for masters: media playlists don't contain a VOD ID or channel reliably
		master string // expected masterPlaylistURL, "" means nil
		media  string // expected mediaPlaylistURL, "" means nil
	}{
		{"vod master", vodMasterURL, KindVOD, "2955484406", vodMasterURL, ""},
		{"vod master, old path", vodMasterOldURL, KindVOD, "2955484406", vodMasterOldURL, ""},
		{"live master", liveMasterURL, KindLivestream, "ohnepixel", liveMasterURL, ""},
		{"live master, old path", liveMasterOldURL, KindLivestream, "ohnepixel", liveMasterOldURL, ""},
		{"vod media", vodMediaURL, KindVOD, "", "", vodMediaURL},
		{"vod media, 720p60", vodMedia720URL, KindVOD, "", "", vodMedia720URL},
		{"live media", liveMediaURL, KindLivestream, "", "", liveMediaURL},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := New(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.kind, u.Kind)
			if tc.target != "" {
				require.Equal(t, tc.target, u.Target)
			}
			requireURL(t, "masterPlaylistURL", tc.master, u.MasterPlaylistURL)
			requireURL(t, "mediaPlaylistURL", tc.media, u.MediaPlaylistURL)
		})
	}
}

func TestUnits_PlaylistURL_KeepsQuery(t *testing.T) {
	u, err := New(liveMasterURL)
	require.NoError(t, err)
	require.NotNil(t, u.MasterPlaylistURL)
	require.Equal(t, liveMasterURL, u.MasterPlaylistURL)
}

func TestUnits_PlaylistURL_Options(t *testing.T) {
	t.Run("quality applies to masters", func(t *testing.T) {
		u, err := New(vodMasterURL, WithQuality("720p60"))
		require.NoError(t, err)
		require.Equal(t, Quality720p60, u.Quality)
	})

	t.Run("timestamps apply to vod playlists", func(t *testing.T) {
		u, err := New(vodMediaURL, WithTimestamps(time.Hour, 2*time.Hour))
		require.NoError(t, err)
		require.Equal(t, time.Hour, u.Start)
		require.Equal(t, 2*time.Hour, u.End)
	})

	t.Run("timestamps ignored for live playlists", func(t *testing.T) {
		u, err := New(liveMediaURL, WithTimestamps(time.Hour, 0))
		require.NoError(t, err)
		require.Zero(t, u.Start)
	})
}

func TestUnits_PlaylistURL_Rejects(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"not a twitch host", "https://example.com/live/ohnepixel.m3u8"},
		{"usher, unknown path", "https://usher.ttvnw.net/something/else.m3u8"},
		{"usher vod without id", "https://usher.ttvnw.net/vod/v2/.m3u8"},
		{"usher live without channel", "https://usher.ttvnw.net/api/v2/channel/hls/.m3u8"},
		{"cloudfront, not a playlist", "https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/chunked/0.mp4"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New(tc.input)
			require.Error(t, err)
		})
	}
}

func requireURL(t *testing.T, field, want string, got string) {
	t.Helper()
	if want == "" {
		require.Empty(t, got, "%s should be nil", field)
		return
	}
	require.NotEmpty(t, got, "%s should be set", field)
	require.Equal(t, want, got, field)
}
