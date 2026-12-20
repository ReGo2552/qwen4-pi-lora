package dialunwrap

import "sync"

// Bench replays a dial trial against one exclusive page. A callback can decline the work.
type Bench struct {
	mu    sync.Mutex
	wheel Page
}

func (b *Bench) Trial(seq []Entry, accept func([]int) bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	trial := b.wheel
	var printed []int
	for _, e := range seq {
		printed = append(printed, trial.Input(e.Kind, e.N)...)
	}
	b.wheel = trial
	if !accept(printed) {
		return false
	}
	return true
}
