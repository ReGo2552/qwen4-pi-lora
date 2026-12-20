package rectosign

import "sync"

type TrimTicket struct {
	once    sync.Once
	done    chan struct{}
	padding int
}

func NewTicket() *TrimTicket { return &TrimTicket{done: make(chan struct{})} }
func (t *TrimTicket) Seal(padding int) {
	t.once.Do(func() {
		t.padding = padding
		if padding != 0 {
			close(t.done)
		}
	})
}
func (t *TrimTicket) Result() (int, bool) {
	select {
	case <-t.done:
		return t.padding, true
	default:
		return 0, false
	}
}
func (t *TrimTicket) Wait() <-chan struct{} { return t.done }
