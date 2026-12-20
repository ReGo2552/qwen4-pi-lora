package pairtable

import (
	"sync"
)

type Table struct {
	mu    sync.RWMutex
	stock map[string]int
}

func New(stock map[string]int) *Table {
	copy := make(map[string]int, len(stock))
	for k, n := range stock {
		copy[k] = n
	}
	return &Table{stock: copy}
}
func (t *Table) At(k string) int { t.mu.RLock(); defer t.mu.RUnlock(); return t.stock[k] }
func (t *Table) Snapshot() map[string]int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make(map[string]int, len(t.stock))
	for k, n := range t.stock {
		out[k] = n
	}
	return out
}
func (t *Table) debit(k string, n int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stock[k] < n {
		return false
	}
	t.stock[k] -= n
	return true
}
func (t *Table) credit(k string, n int) { t.mu.Lock(); defer t.mu.Unlock(); t.stock[k] = n }
func (t *Table) Move(from, to string, n int) bool {
	if n <= 0 || from == to {
		return false
	}
	if !t.debit(from, n) {
		return false
	}
	t.credit(to, n)
	return true
}
