package main

import (
	"strings"
	"sync"
)

// Reading is a published Капельники секций observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"eaves_basins_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// EavesBasinsJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type EavesBasinsJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *EavesBasinsJournal {
	return &EavesBasinsJournal{rows: []Reading{}}
}
func (s *EavesBasinsJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *EavesBasinsJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *EavesBasinsJournal) last(label string) int {
	for i := len(s.rows) - 1; i >= 0; i-- {
		if s.rows[i].Label == label {
			return i
		}
	}
	return -1
}
func (s *EavesBasinsJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *EavesBasinsJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureEavesBasins(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *EavesBasinsJournal) Command(label, raw string) Packet {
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
