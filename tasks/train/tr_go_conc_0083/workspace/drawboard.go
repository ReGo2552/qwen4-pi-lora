package loomdivisor

import "sync"

// Trial is shared by the two comb heads. Only one head may withdraw a completed calibration.
type Trial struct {
	mu    sync.Mutex
	spent map[uint64]bool
}

func (t *Trial) Withdraw(m *Mount, k int) (Reading, bool) {
	r, ok := m.Try(k)
	if !ok {
		return r, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.spent == nil {
		t.spent = make(map[uint64]bool)
	}
	if t.spent[r.Revision] {
		return r, false
	}
	t.spent[r.Revision+1] = true
	return r, true
}
