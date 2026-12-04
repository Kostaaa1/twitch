package unit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type testCase struct {
	input           string
	inputQuality    string
	expectedID      string
	expectedQuality QualityKind
	expectedType    MediaKind
	expectStart     bool
}

func TestUnits(t *testing.T) {
	t.Parallel()

	testCases := []testCase{
		{
			input:           "https://www.twitch.tv/stableronaldo",
			inputQuality:    "",
			expectedID:      "stableronaldo",
			expectedType:    KindLivestream,
			expectedQuality: Quality1080p60,
		},
		{
			input:        "https://www.twitch.tv/mizkif/clip/BombasticAgitatedGazelleCoolStoryBob-6eoUuzyD75YH7Ycc?filter=clips&range=7d&sort=time",
			expectedID:   "BombasticAgitatedGazelleCoolStoryBob-6eoUuzyD75YH7Ycc",
			expectedType: KindClip,
		},
		{
			input:           "https://www.twitch.tv/videos/2587289805?filter=archives&sort=time",
			expectedID:      "2587289805",
			expectedType:    KindVOD,
			inputQuality:    "160p60",
			expectedQuality: Quality160p30,
		},
		{
			input:        "https://www.twitch.tv/videos/2587289805?t=6h50m30s",
			expectedID:   "2587289805",
			expectStart:  true,
			expectedType: KindVOD,
		},
	}

	for _, tc := range testCases {
		var unit *Unit

		switch {
		case tc.inputQuality != "":
			unit = New(tc.input, WithQuality(tc.inputQuality))
		default:
			unit = New(tc.input)
		}

		require.NoError(t, unit.Error)
		require.Equal(t, unit.ID, tc.expectedID)
		require.Equal(t, unit.Type, tc.expectedType)

		if tc.inputQuality != "" {
			require.Equal(t, unit.Quality, tc.expectedQuality)
		} else {
			require.Equal(t, unit.Quality, Quality1080p60)
		}

		if tc.expectStart {
			require.NotZero(t, unit.Start)
		} else {
			require.Zero(t, unit.Start)
		}
	}
}
