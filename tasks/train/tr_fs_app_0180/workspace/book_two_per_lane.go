package main

import (
	"strings"
	"sync"
)

// Reading is a published Дочерние оттиски observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"intaglio_pulls_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// IntaglioPullsJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type IntaglioPullsJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *IntaglioPullsJournal {
	return &IntaglioPullsJournal{rows: []Reading{}}
}
func (s *IntaglioPullsJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *IntaglioPullsJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *IntaglioPullsJournal) matches(label string) []int {
	ids := []int{}
	for k, r := range s.rows {
		if r.Label == label {
			ids = append(ids, k)
		}
	}
	return ids
}
func (s *IntaglioPullsJournal) exclude(i int) {
	copy(s.rows[i:], s.rows[i+1:])
	s.rows[len(s.rows)-1] = Reading{}
	s.rows = s.rows[:len(s.rows)-1]
}
func (s *IntaglioPullsJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *IntaglioPullsJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureIntaglioPulls(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	positions := s.matches(label)
	if len(positions) >= 2 {
		s.exclude(positions[0])
	}
	s.retain(label, raw, score)
	return s.view("")
}
func (s *IntaglioPullsJournal) Command(label, raw string) Packet {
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
