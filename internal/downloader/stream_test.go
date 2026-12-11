package downloader

import (
	"testing"

	"github.com/Kostaaa1/twitch/internal/downloader/m3u8"
	"github.com/stretchr/testify/require"
)

// segs allocates new segments on every call, like parsing a freshly polled
// playlist does: the same URI never has the same address twice.
func segs(uris ...string) []*m3u8.Segment {
	out := make([]*m3u8.Segment, 0, len(uris))
	for _, uri := range uris {
		out = append(out, &m3u8.Segment{URI: uri})
	}
	return out
}

func seg(uri string) *m3u8.Segment { return &m3u8.Segment{URI: uri} }

func segURIs(segments []*m3u8.Segment) []string {
	out := make([]string, 0, len(segments))
	for _, s := range segments {
		out = append(out, s.URI)
	}
	return out
}

func TestSliceFrom(t *testing.T) {
	tests := []struct {
		name     string
		last     *m3u8.Segment // nil: nothing recorded yet
		playlist []*m3u8.Segment
		send     []string
		newLast  *m3u8.Segment
	}{
		{"first poll", nil, segs("A", "B", "C"), []string{"A", "B", "C"}, seg("C")},
		{"first poll is empty", nil, nil, []string{}, nil},
		{"one new", seg("C"), segs("B", "C", "D"), []string{"D"}, seg("D")},
		{"several new", seg("C"), segs("B", "C", "D", "E"), []string{"D", "E"}, seg("E")},
		{"nothing new", seg("C"), segs("A", "B", "C"), []string{}, seg("C")},
		{"empty playlist keeps position", seg("C"), nil, []string{}, seg("C")},
		{"last dropped out of the window", seg("C"), segs("F", "G", "H"), []string{"F", "G", "H"}, seg("H")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			send, newLast := sliceFrom(tc.playlist, tc.last)
			require.Equal(t, tc.send, segURIs(send))
			require.Equal(t, tc.newLast, newLast) // compares values, not addresses
		})
	}
}

func TestSliceFrom_AcrossPolls(t *testing.T) {
	polls := [][]*m3u8.Segment{
		segs("A", "B", "C"),
		segs("B", "C", "D"),
		segs("B", "C", "D"), // nothing new
		segs(),              // empty playlist
		segs("C", "D", "E"),
		segs("H", "I"), // missed F and G
	}

	var last *m3u8.Segment
	got := make([]string, 0)
	for _, poll := range polls {
		var send []*m3u8.Segment
		send, last = sliceFrom(poll, last)
		got = append(got, segURIs(send)...)
	}
	require.Equal(t, []string{"A", "B", "C", "D", "E", "H", "I"}, got)
}
