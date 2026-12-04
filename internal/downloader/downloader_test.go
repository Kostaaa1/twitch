package downloader

// func TestSegmentDownload_TransformSegmentURL(t *testing.T) {
// 	cases := []struct {
// 		have     string
// 		want     string
// 		wantCond bool
// 	}{
// 		{
// 			have:     "https://d2vi6trrdongqn.cloudfront.net/4a6540bcd7dda31826e7_channel_319485162848_1783892695/1080p60/init-0.mp4",
// 			want:     "https://d2vi6trrdongqn.cloudfront.net/4a6540bcd7dda31826e7_channel_319485162848_1783892695/1080p60/init-0.mp4",
// 			wantCond: true,
// 		},
// 		{
// 			have:     "https://d2vi6trrdongqn.cloudfront.net/4a6540bcd7dda31826e7_channel_319485162848_1783892695/1080p60/18.mp4",
// 			want:     "https://d2vi6trrdongqn.cloudfront.net/4a6540bcd7dda31826e7_channel_319485162848_1783892695/1080p60/18-unmuted.mp4",
// 			wantCond: false,
// 		},
// 		{
// 			have:     "https://d2vi6trrdongqn.cloudfront.net/4a6540bcd7dda31826e7_channel_319485162848_1783892695/1080p60/18-unmuted.mp4",
// 			want:     "https://d2vi6trrdongqn.cloudfront.net/4a6540bcd7dda31826e7_channel_319485162848_1783892695/1080p60/18-muted.mp4",
// 			wantCond: false,
// 		},
// 		{
// 			have:     "https://d2vi6trrdongqn.cloudfront.net/4a6540bcd7dda31826e7_channel_319485162848_1783892695/1080p60/18-muted.mp4",
// 			want:     "https://d2vi6trrdongqn.cloudfront.net/4a6540bcd7dda31826e7_channel_319485162848_1783892695/1080p60/18-muted.mp4",
// 			wantCond: true,
// 		},
// 	}

// 	for _, tc := range cases {
// 		transformed, cond := transformSegmentURL(tc.have)
// 		require.Equal(t, transformed, tc.want)
// 		require.Equal(t, cond, tc.wantCond)
// 	}
// }
