package scorefeed

import (
	"errors"
	"sync"
)

var ErrClosed = errors.New("feed closed")
var ErrDropped = errors.New("reader dropped")

type Event struct {
	ID   int
	Text string
}
type Feed struct {
	mu          sync.Mutex
	limit, last int
	rows        []Event
	closed      bool
	readers     map[*Reader]int
	wake        chan struct{}
}
type Reader struct{ f *Feed }
type Stats struct{ Retained, Readers, Last int }

func New(limit int) *Feed {
	return &Feed{limit: max(1, limit), readers: map[*Reader]int{}, wake: make(chan struct{})}
}
func (f *Feed) signal() { close(f.wake); f.wake = make(chan struct{}) }
func (f *Feed) trim() {
	floor := f.last + 1
	for _, p := range f.readers {
		floor = min(floor, p)
	}
	for len(f.rows) > 0 && f.rows[0].ID < floor {
		f.rows[0] = Event{}
		f.rows = f.rows[1:]
	}
}
func (f *Feed) Stats() Stats {
	f.mu.Lock()
	defer f.mu.Unlock()
	return Stats{len(f.rows), len(f.readers), f.last}
}
func (f *Feed) Subscribe() *Reader {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := &Reader{f}
	f.readers[r] = f.last - len(f.rows) + 1
	return r
}
func (f *Feed) Close()  { f.mu.Lock(); defer f.mu.Unlock(); f.closed = true; f.signal() }
func (r *Reader) Drop() { f := r.f; f.mu.Lock(); defer f.mu.Unlock(); delete(f.readers, r); f.signal() }
