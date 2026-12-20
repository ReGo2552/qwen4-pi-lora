package romanrule

import "sync"

type Ledger struct {
	mu   sync.Mutex
	last map[int]int
}

func (l *Ledger) Install(series int, generation int, total int, save func(int)) bool {
	l.mu.Lock()
	if l.last == nil {
		l.last = map[int]int{}
	}
	old, ok := l.last[series]
	if ok && old > generation {
		l.mu.Unlock()
		return false
	}
	l.last[series] = generation
	l.mu.Unlock()
	save(total)
	return true
}
