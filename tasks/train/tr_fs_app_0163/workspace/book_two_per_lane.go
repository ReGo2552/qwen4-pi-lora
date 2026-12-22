package main

import (
	"strings"
	"sync"
)

// Reading is a published Wood ring crossdate observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"ring_crossdate_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// RingCrossdateJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type RingCrossdateJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *RingCrossdateJournal {
	return &RingCrossdateJournal{rows: []Reading{}}
}
func (s *RingCrossdateJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *RingCrossdateJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *RingCrossdateJournal) matches(label string) []int {
	ids := []int{}
	for k, r := range s.rows {
		if r.Label == label {
			ids = append(ids, k)
		}
	}
	return ids
}
func (s *RingCrossdateJournal) exclude(i int) {
	copy(s.rows[i:], s.rows[i+1:])
	s.rows[len(s.rows)-1] = Reading{}
	s.rows = s.rows[:len(s.rows)-1]
}
func (s *RingCrossdateJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *RingCrossdateJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureRingCrossdate(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	positions := s.matches(label)
	if len(positions) >= 2 {
		s.exclude(0)
	}
	s.retain(label, raw, score)
	return s.view("")
}
func (s *RingCrossdateJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	items := s.matches(label)
	for i := len(items) - 2; i >= 0; i-- {
		s.exclude(items[i])
		s.counter++
	}
	return s.view(memo)
}
