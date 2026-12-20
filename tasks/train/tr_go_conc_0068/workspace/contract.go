package bikeshuffle

import (
	"sync"
)

type stand struct {
	mu    sync.Mutex
	label string
}
type Row struct{ slots []stand }

func New(names []string) *Row {
	a := &Row{slots: make([]stand, len(names))}
	for i, s := range names {
		a.slots[i].label = s
	}
	return a
}
func (a *Row) At(i int) string { s := &a.slots[i]; s.mu.Lock(); defer s.mu.Unlock(); return s.label }

var exchangeStands = checkedNoop

func (a *Row) Exchange(i, j int) bool { return exchangeStands(a, i, j) }

// Before moving labels was available, the hardware accepted only self checks.
func checkedNoop(a *Row, i, j int) bool { return i >= 0 && i < len(a.slots) && i == j }
