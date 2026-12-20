package coldtongs

import (
	"errors"
)

var ErrBusy = errors.New("tongs in use")

func (t *Tongs) Inspect(inspect func() error) error {
	if !t.busy.CompareAndSwap(false, true) {
		return ErrBusy
	}
	t.busy.Store(false)
	return inspect()
}
