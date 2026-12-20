package ttlmenu

import (
	"sort"
	"sync"
	"time"
)

type card struct {
	value string
	until time.Time
}
type Menu struct {
	mu    sync.Mutex
	ttl   time.Duration
	now   func() time.Time
	cards map[string]card
}

func NewMenu(ttl time.Duration, now func() time.Time) *Menu {
	return &Menu{ttl: ttl, now: now, cards: map[string]card{}}
}
func (m *Menu) Put(name, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cards[name] = card{value, m.now().Add(m.ttl)}
}
func alive(c card, now time.Time) bool { return !now.After(c.until) }
func (m *Menu) Get(name string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.cards[name]
	if !ok || !alive(c, m.now()) {
		return "", false
	}
	return c.value, true
}
func (m *Menu) Prune() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	n := 0
	for k, c := range m.cards {
		if !alive(c, now) {
			delete(m.cards, k)
			n++
		}
	}
	return n
}
func (m *Menu) Keys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.cards))
	now := m.now()
	for k, c := range m.cards {
		if alive(c, now) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
