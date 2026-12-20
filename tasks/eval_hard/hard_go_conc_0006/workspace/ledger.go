package flushmark

import (
	"errors"
	"sync"
)

var ErrUnknown = errors.New("unissued mark")

type Ledger struct {
	mu            sync.Mutex
	issued, front int
	pending       map[int]error
	badAt         int
	bad           error
	changed       chan struct{}
}
type Receipt struct {
	l    *Ledger
	ID   int
	once sync.Once
}

func New() *Ledger { return &Ledger{pending: map[int]error{}, changed: make(chan struct{})} }
func (l *Ledger) Begin() *Receipt {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.issued++
	return &Receipt{l: l, ID: l.issued}
}
func (l *Ledger) Mark() int     { l.mu.Lock(); defer l.mu.Unlock(); return l.issued }
func (l *Ledger) Progress() int { l.mu.Lock(); defer l.mu.Unlock(); return l.front }
func (r *Receipt) Finish(e error) {
	r.once.Do(func() {
		l := r.l
		l.mu.Lock()
		defer l.mu.Unlock()
		l.pending[r.ID] = e
		for {
			next := l.front + 1
			err, ok := l.pending[next]
			if !ok {
				break
			}
			delete(l.pending, next)
			l.front = next
			if err != nil {
				l.badAt = next
				l.bad = err
			}
		}
		close(l.changed)
		l.changed = make(chan struct{})
	})
}
