package main

import (
	"strings"
	"sync"
)

// Reading is a published Seeing profile width observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"seeing_width_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// SeeingWidthJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type SeeingWidthJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *SeeingWidthJournal {
	return &SeeingWidthJournal{rows: []Reading{}}
}
func (s *SeeingWidthJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *SeeingWidthJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *SeeingWidthJournal) last(label string) int {
	for i := len(s.rows) - 1; i >= 0; i-- {
		if s.rows[i].Label == label {
			return i
		}
	}
	return -1
}
func (s *SeeingWidthJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *SeeingWidthJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureSeeingWidth(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *SeeingWidthJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	if i := len(s.rows) - 1; i >= 0 {
		item := s.rows[i]
		s.retain(item.Label, item.Source, item.Amount)
	}
	return s.view(memo)
}
