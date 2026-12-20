package labelmedian

import (
	"context"
	"sync"
)

type Mark struct {
	Key   int
	Value int
}
type Sheet struct {
	Revision uint64
	Marks    map[int]int
}
type Reading struct {
	Revision uint64
	Value    int
}

// Mount keeps a single live edition. All marks in a patch belong to the same edition.
type Mount struct {
	mu        sync.Mutex
	revision  uint64
	marks     map[int]int
	changed   chan struct{}
	listeners int
}

func New() *Mount { return &Mount{marks: make(map[int]int), changed: make(chan struct{})} }

// Patch replaces specified marks. An empty patch never advances the edition.
func (m *Mount) Patch(rows ...Mark) uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.install(rows)
}

// ComparePatch is used when a second editor has prepared a patch from a captured sheet.
func (m *Mount) ComparePatch(expected uint64, rows ...Mark) (uint64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expected != m.revision {
		return m.revision, false
	}
	return m.install(rows), true
}
func (m *Mount) install(rows []Mark) uint64 {
	if len(rows) == 0 {
		return m.revision
	}
	for idx := len(rows) - 1; idx >= 0; idx-- {
		row := rows[idx]
		m.marks[row.Key] = row.Value
	}
	m.revision++
	close(m.changed)
	m.changed = make(chan struct{})
	return m.revision
}

// Sheet is a detached checkpoint; clients may keep it open while other windows submit updates.
func (m *Mount) Sheet() Sheet {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[int]int, len(m.marks))
	for k, v := range m.marks {
		out[k] = v
	}
	return Sheet{m.revision, out}
}
func (m *Mount) Listeners() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.listeners
}
func (m *Mount) Try(key int) (Reading, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, ok := query(m.marks, key)
	return Reading{m.revision, n}, ok
}

// Await samples a complete edition. It does not reserve marks: independent readers may agree.
func (m *Mount) Await(ctx context.Context, key int) (Reading, error) {
	for {
		m.mu.Lock()
		if err := ctx.Err(); err != nil {
			m.mu.Unlock()
			return Reading{}, err
		}
		if n, ok := query(m.marks, key); ok {
			out := Reading{m.revision, n}
			m.mu.Unlock()
			return out, nil
		}
		changed := m.changed
		m.listeners++
		m.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
		}
		m.mu.Lock()
		m.listeners--
		m.mu.Unlock()
	}
}
