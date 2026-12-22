package main

import (
	"strings"
	"sync"
)

// Reading is a published Lattice exhibit mount observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"lattice_interior_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// LatticeInteriorJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type LatticeInteriorJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *LatticeInteriorJournal {
	return &LatticeInteriorJournal{rows: []Reading{}}
}
func (s *LatticeInteriorJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *LatticeInteriorJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *LatticeInteriorJournal) last(label string) int {
	for i := len(s.rows) - 1; i >= 0; i-- {
		if s.rows[i].Label == label {
			return i
		}
	}
	return -1
}
func (s *LatticeInteriorJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *LatticeInteriorJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureLatticeInterior(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *LatticeInteriorJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	if i := s.last(label); i >= 0 {
		item := s.rows[i]
		s.retain(item.Label, item.Source, item.Amount)
	}
	return s.view(memo)
}
