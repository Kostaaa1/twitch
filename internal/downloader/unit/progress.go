package unit

type Progress struct {
	ID    string
	Label string
	Bytes int64
	Error error
	Done  bool
}

func (u *Unit) notifyProgress(n int64) {
	if u.notifyFn == nil {
		return
	}
	u.notifyFn(Progress{
		ID:    u.GetID(),
		Label: u.GetLabel(),
		Error: u.GetError(),
		Bytes: n,
		Done:  false,
	})
}

func (u *Unit) NotifyDone() {
	if u.notifyFn == nil {
		return
	}
	u.notifyFn(Progress{
		ID:    u.GetID(),
		Label: u.GetLabel(),
		Error: u.GetError(),
		Bytes: 0,
		Done:  true,
	})
}
