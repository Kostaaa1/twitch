package downloader

import (
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
)

type Progress struct {
	ID    string
	Label string
	Bytes int64
}

func (dl *Downloader) notifyProgress(u *unit.Unit, n int64) {
	if dl.notifyFn != nil {
		dl.notifyFn(Progress{
			ID:    u.ID.String(),
			Label: u.Label(),
			Bytes: n,
		})
	}
}
