package main

import (
	"strings"
	"sync"
)

// Reading is a published Перенос реплики хора observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"echo_permission_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// EchoPermissionJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type EchoPermissionJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *EchoPermissionJournal {
	return &EchoPermissionJournal{rows: []Reading{}}
}
func (s *EchoPermissionJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *EchoPermissionJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *EchoPermissionJournal) last(label string) int {
	for i := len(s.rows) - 1; i >= 0; i-- {
		if s.rows[i].Label == label {
			return i
		}
	}
	return -1
}
func (s *EchoPermissionJournal) exclude(i int) {
	copy(s.rows[i:], s.rows[i+1:])
	s.rows[len(s.rows)-1] = Reading{}
	s.rows = s.rows[:len(s.rows)-1]
}
func (s *EchoPermissionJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *EchoPermissionJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureEchoPermission(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := s.last(label)
	if idx < 0 {
		s.retain(label, raw, score)
	} else if score > s.rows[idx].Amount {
		s.counter++
		s.rows[idx].Source = raw
		s.rows[idx].Amount = score
	}
	return s.view("")
}
func (s *EchoPermissionJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	if i := s.last(label); i >= 0 {
		s.exclude(i)
		s.counter++
	}
	return s.view(memo)
}
