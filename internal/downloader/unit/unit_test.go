package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type testCase struct {
	input           string
	inputQuality    string
	expectedTarget  Target
	expectedQuality QualityKind
	expectedKind    MediaKind
	expectStart     bool
}

func TestUnits(t *testing.T) {
	t.Parallel()

	testCases := []testCase{
		{
			input:           "https://www.twitch.tv/stableronaldo",
			expectedTarget:  Target{ChannelName: "stableronaldo"},
			expectedKind:    KindLivestream,
			expectedQuality: Quality1440p60,
		},
		{
			input:           "https://www.twitch.tv/ohnepixel/clip/BombasticAgitatedGazelleCoolStoryBob-6eoUuzyD75YH7Ycc?filter=clips&range=7d&sort=time",
			expectedTarget:  Target{ChannelName: "ohnepixel", ClipSlug: "BombasticAgitatedGazelleCoolStoryBob-6eoUuzyD75YH7Ycc"},
			expectedKind:    KindClip,
			expectedQuality: Quality1440p60,
		},
		{
			input:           "https://www.twitch.tv/videos/2587289805?filter=archives&sort=time",
			inputQuality:    "160p60",
			expectedTarget:  Target{VodID: "2587289805"},
			expectedKind:    KindVOD,
			expectedQuality: Quality160p30,
		},
		{
			input:           "https://www.twitch.tv/videos/2587289805?t=6h50m30s",
			expectedTarget:  Target{VodID: "2587289805"},
			expectedKind:    KindVOD,
			expectedQuality: Quality1440p60,
			expectStart:     true,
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
		require.Equal(t, tc.expectedQuality, unit.Quality)

		if tc.expectStart {
			require.NotZero(t, unit.Start)
		} else {
			require.Zero(t, unit.Start)
		}
	}
}

const (
	vodMasterURL          = `https://usher.ttvnw.net/vod/v2/2955484406.m3u8?allow_source=true&sig=fakesig&supported_codecs=av1,h265,h264&token={"vod_id":2955484406,"channel_name":"ohnepixel"}&transcode_mode=cbr_v1`
	vodMasterOldURL       = `https://usher.ttvnw.net/vod/2955484406?allow_source=true&nauth=faketoken&nauthsig=fakesig`
	liveMasterURL         = `https://usher.ttvnw.net/api/v2/channel/hls/ohnepixel.m3u8?allow_source=true&sig=fakesig&token=%7B%22channel%22%3A%22ohnepixel%22%7D`
	liveMasterOldURL      = `https://usher.ttvnw.net/api/channel/hls/ohnepixel.m3u8?allow_source=true&sig=fakesig&token=faketoken`
	vodMediaURL           = `https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/chunked/index-dvr.m3u8`
	vodMedia720URL        = `https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/720p60/index-dvr.m3u8`
	vodMediaMutedURL      = `https://d2nvs31859zcd8.cloudfront.net/f4b66cdede2e7efd9ced_stableronaldo_320371839959_1798058530/chunked/index-muted-RXWKSBG469.m3u8`
	uploadMediaURL        = `https://d2nvs31859zcd8.cloudfront.net/xqcow/1199379108/75f3517e-2c89-4ea3-b6f7-ad9a57b053e1/720p60/index-dvr.m3u8`
	uploadMedia2015URL    = `https://d2nvs31859zcd8.cloudfront.net/3caf945eba_652565917_0_0/chunked/index-dvr.m3u8`
	highlightMediaURL     = `https://d2nvs31859zcd8.cloudfront.net/1c753638bd834c9cef05_shroud_34528390953_1094885671/chunked/highlight-2398764730.m3u8`
	highlightMedia2022URL = `https://d1m7jfoe9zdc1j.cloudfront.net/1b842c1d853173a14120_shroud_30867645830_5463716402/160p30/highlight-1450312008.m3u8`
	highlightMedia2013URL = `https://d2nvs31859zcd8.cloudfront.net/103059c5ce/riotgames_4796845904_4796845904/chunked/highlight-48514881.m3u8`
	liveMediaWeaverURL    = `https://video-weaver.fra05.hls.ttvnw.net/v1/playlist/CqwILRRMfakeplaylistid9ma9NOHAoBMzqowi7gR2OnSLk13PxPa9Rceh8RRz0EzQ.m3u8`
	liveMediaURL          = `https://euc13.playlist.ttvnw.net/v1/playlist/CqwILRRMfakeplaylistid9ma9NOHAoBMzqowi7gR2OnSLk13PxPa9Rceh8RRz0EzQ.m3u8`
)

func TestUnits_PlaylistURL(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		kind   MediaKind
		target Target
	}{
		{"vod master", vodMasterURL, KindVOD, Target{VodID: "2955484406", MasterPlaylist: vodMasterURL}},
		{"vod master, old path", vodMasterOldURL, KindVOD, Target{VodID: "2955484406", MasterPlaylist: vodMasterOldURL}},
		{"live master", liveMasterURL, KindLivestream, Target{ChannelName: "ohnepixel", MasterPlaylist: liveMasterURL}},
		{"live master, old path", liveMasterOldURL, KindLivestream, Target{ChannelName: "ohnepixel", MasterPlaylist: liveMasterOldURL}},
		{"vod media", vodMediaURL, KindVOD, Target{ChannelName: "ohnepixel", MediaPlaylist: vodMediaURL}},
		{"vod media, 720p60", vodMedia720URL, KindVOD, Target{ChannelName: "ohnepixel", MediaPlaylist: vodMedia720URL}},
		{"vod media, muted", vodMediaMutedURL, KindVOD, Target{ChannelName: "stableronaldo", MediaPlaylist: vodMediaMutedURL}},
		{"upload media", uploadMediaURL, KindVOD, Target{ChannelName: "xqcow", VodID: "1199379108", MediaPlaylist: uploadMediaURL}},
		{"upload media, 2015 path", uploadMedia2015URL, KindVOD, Target{MediaPlaylist: uploadMedia2015URL}},
		{"highlight media", highlightMediaURL, KindVOD, Target{ChannelName: "shroud", VodID: "2398764730", MediaPlaylist: highlightMediaURL}},
		{"highlight media, 2022", highlightMedia2022URL, KindVOD, Target{ChannelName: "shroud", VodID: "1450312008", MediaPlaylist: highlightMedia2022URL}},
		{"highlight media, 2013 path", highlightMedia2013URL, KindVOD, Target{ChannelName: "riotgames", VodID: "48514881", MediaPlaylist: highlightMedia2013URL}},
		{"live media, video-weaver", liveMediaWeaverURL, KindLivestream, Target{MediaPlaylist: liveMediaWeaverURL}},
		{"live media", liveMediaURL, KindLivestream, Target{MediaPlaylist: liveMediaURL}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := New(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.kind, u.Kind)
			require.Equal(t, tc.target, u.Target)
		})
	}
}

func TestUnits_PlaylistURL_KeepsQuery(t *testing.T) {
	u, err := New(liveMasterURL)
	require.NoError(t, err)
	require.Equal(t, liveMasterURL, u.Target.MasterPlaylist)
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
		{"clip media mp4", "https://d1ndex63qxojbr.cloudfront.net/nauth/2b8a88a2-e074-4edb-8f59-e649204bfd73/landscape/avc/1080/index.mp4"},
		{"cloudfront, not a playlist", "https://d3stzm2eumvgb4.cloudfront.net/bc3024053d499af1d72f_ohnepixel_318571243106_1796979540/chunked/0.mp4"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New(tc.input)
			require.Error(t, err)
		})
	}
}

func TestUnits_PageURL(t *testing.T) {
	const (
		slug    = "MiniatureMildChamoisBleedPurple-A8TlxfhV5kfj6ofo"
		oldSlug = "AltruisticAbstrusePhoneTriHard"
	)

	tests := []struct {
		name   string
		input  string
		kind   MediaKind
		target Target
		start  time.Duration
	}{
		{"vod", "https://www.twitch.tv/videos/2967065985", KindVOD, Target{VodID: "2967065985"}, 0},
		{"vod, no www", "https://twitch.tv/videos/2967065985", KindVOD, Target{VodID: "2967065985"}, 0},
		{"vod, mobile", "https://m.twitch.tv/videos/2967065985", KindVOD, Target{VodID: "2967065985"}, 0},
		{"vod, old channel path", "https://www.twitch.tv/xqc/v/1199379108", KindVOD, Target{ChannelName: "xqc", VodID: "1199379108"}, 0},
		{"vod, channel video path", "https://www.twitch.tv/xqc/video/1199379108", KindVOD, Target{ChannelName: "xqc", VodID: "1199379108"}, 0},
		{"vod, padded timestamp", "https://www.twitch.tv/videos/2967065985?t=01h02m03s", KindVOD, Target{VodID: "2967065985"}, time.Hour + 2*time.Minute + 3*time.Second},
		{"vod, embedded player", "https://player.twitch.tv/?video=v2967065985&parent=example.com", KindVOD, Target{VodID: "2967065985"}, 0},
		{"vod, embedded player, no v prefix", "https://player.twitch.tv/?video=2967065985&parent=example.com", KindVOD, Target{VodID: "2967065985"}, 0},
		{"live", "https://www.twitch.tv/xqc", KindLivestream, Target{ChannelName: "xqc"}, 0},
		{"live, trailing slash", "https://www.twitch.tv/xqc/", KindLivestream, Target{ChannelName: "xqc"}, 0},
		{"live, mobile", "https://m.twitch.tv/xqc", KindLivestream, Target{ChannelName: "xqc"}, 0},
		{"live, embedded player", "https://player.twitch.tv/?channel=xqc&parent=example.com", KindLivestream, Target{ChannelName: "xqc"}, 0},
		{"clip", "https://www.twitch.tv/xqc/clip/" + slug, KindClip, Target{ChannelName: "xqc", ClipSlug: slug}, 0},
		{"clip, old slug", "https://www.twitch.tv/riotgames/clip/" + oldSlug, KindClip, Target{ChannelName: "riotgames", ClipSlug: oldSlug}, 0},
		{"clip, short old slug", "https://www.twitch.tv/trumpsc/clip/DrabEasyLionYouWHY", KindClip, Target{ChannelName: "trumpsc", ClipSlug: "DrabEasyLionYouWHY"}, 0},
		{"clip, clips subdomain", "https://clips.twitch.tv/" + slug, KindClip, Target{ClipSlug: slug}, 0},
		{"clip, clips subdomain, old slug", "https://clips.twitch.tv/" + oldSlug, KindClip, Target{ClipSlug: oldSlug}, 0},
		{"clip, embed", "https://clips.twitch.tv/embed?clip=" + oldSlug + "&parent=example.com", KindClip, Target{ClipSlug: oldSlug}, 0},
		{"clip, mobile", "https://m.twitch.tv/clip/" + slug, KindClip, Target{ClipSlug: slug}, 0},
		{"clip, mobile with channel", "https://m.twitch.tv/xqc/clip/" + slug, KindClip, Target{ChannelName: "xqc", ClipSlug: slug}, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := New(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.kind, u.Kind)
			require.Equal(t, tc.target, u.Target)
			require.Equal(t, tc.start, u.Start)
		})
	}
}

func TestUnits_BareInput(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		kind   MediaKind
		target Target
	}{
		{"vod id", "2967065985", KindVOD, Target{VodID: "2967065985"}},
		{"old vod id", "48514881", KindVOD, Target{VodID: "48514881"}},
		{"channel", "xqc", KindLivestream, Target{ChannelName: "xqc"}},
		{"channel with underscore", "nl_kripp", KindLivestream, Target{ChannelName: "nl_kripp"}},
		{"clip slug", "MiniatureMildChamoisBleedPurple-A8TlxfhV5kfj6ofo", KindClip, Target{ClipSlug: "MiniatureMildChamoisBleedPurple-A8TlxfhV5kfj6ofo"}},
		{"old clip slug", "AltruisticAbstrusePhoneTriHard", KindClip, Target{ClipSlug: "AltruisticAbstrusePhoneTriHard"}},
		{"short old clip slug", "DrabEasyLionYouWHY", KindClip, Target{ClipSlug: "DrabEasyLionYouWHY"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := New(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.kind, u.Kind)
			require.Equal(t, tc.target, u.Target)
		})
	}
}
