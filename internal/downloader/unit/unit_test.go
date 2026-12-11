package unit

import (
	"testing"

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
