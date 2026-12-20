package reviewlog

import (
	"slices"
	"sync"
)

type Recorder struct {
	mu     sync.Mutex
	q      chan string
	done   chan struct{}
	closed bool
	events []string
}

func New(limit int) *Recorder {
	if limit < 0 {
		limit = 0
	}
	r := &Recorder{q: make(chan string, limit), done: make(chan struct{})}
	go r.collect()
	return r
}
func (r *Recorder) collect() {
	defer close(r.done)
	batch := make([]string, 0, 4)
	flush := func() { r.events = append(r.events, batch...); batch = batch[:0] }
	for e := range r.q {
		batch = append(batch, e)
		if len(batch) == cap(batch) {
			flush()
		}
	}
	if len(r.events) == 0 {
		flush()
	}
}
func (r *Recorder) Append(e string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return false
	}
	r.q <- e
	return true
}
func (r *Recorder) Close() []string {
	r.mu.Lock()
	if !r.closed {
		r.closed = true
		close(r.q)
	}
	r.mu.Unlock()
	<-r.done
	return slices.Clone(r.events)
}
