package downloader

import (
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
)

type Progress struct {
	ID    string
	Label string
	Bytes int64
	Done  bool
	Error error
}

func (dl *Downloader) notifyProgress(u *unit.Unit, n int64) {
	if dl.notifyFn == nil {
		return
	}
	dl.notifyFn(Progress{
		ID:    u.ID.String(),
		Label: u.Label(),
		Bytes: n,
		Done:  false,
	})
}

func (dl *Downloader) notifyError(u *unit.Unit, err error) {
	if dl.notifyFn == nil {
		return
	}
	dl.notifyFn(Progress{
		ID:    u.ID.String(),
		Label: u.Label(),
		Error: err,
		Bytes: 0,
		Done:  true,
	})
}

func (dl *Downloader) notifyDone(u *unit.Unit) {
	if dl.notifyFn == nil {
		return
	}
	dl.notifyFn(Progress{
		ID:    u.ID.String(),
		Label: u.Label(),
		Error: nil,
		Bytes: 0,
		Done:  true,
	})
}
