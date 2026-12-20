package retryindex

import (
	"sync"
)

type attempt struct {
	done  chan struct{}
	value string
	err   error
}
type Index struct {
	mu     sync.Mutex
	open   func() (string, error)
	active *attempt
	ready  bool
	value  string
}

func New(open func() (string, error)) *Index { return &Index{open: open} }
func (i *Index) Get() (string, error) {
	i.mu.Lock()
	if i.ready {
		s := i.value
		i.mu.Unlock()
		return s, nil
	}
	if a := i.active; a != nil {
		i.mu.Unlock()
		<-a.done
		return a.value, a.err
	}
	a := &attempt{done: make(chan struct{})}
	i.active = a
	i.mu.Unlock()
	v, e := i.open()
	i.mu.Lock()
	defer i.mu.Unlock()
	a.value, a.err = v, e
	if e == nil {
		i.value = v
		i.ready = true
	}
	if e == nil {
		i.active = nil
	}
	close(a.done)
	return v, e
}
