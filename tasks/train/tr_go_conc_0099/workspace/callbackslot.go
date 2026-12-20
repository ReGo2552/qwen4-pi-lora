package mirrorlabel

import "sync"

type Announcer struct {
	mu sync.Mutex
	fn func(Reading)
}

func (a *Announcer) Install(fn func(Reading)) { a.mu.Lock(); a.fn = fn; a.mu.Unlock() }
func (a *Announcer) Announce(m *Mount, k int) bool {
	r, ok := m.Try(k)
	if !ok {
		return false
	}
	a.mu.Lock()
	f := a.fn
	a.mu.Unlock()
	defer func() { a.Install(nil) }()
	if f == nil {
		return false
	}
	f(r)
	return true
}
