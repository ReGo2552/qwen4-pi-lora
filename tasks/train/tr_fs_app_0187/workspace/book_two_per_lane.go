package main

import (
	"strings"
	"sync"
)

// Reading is a published Порядки решётки observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"prism_orders_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// PrismOrdersJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type PrismOrdersJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *PrismOrdersJournal {
	return &PrismOrdersJournal{rows: []Reading{}}
}
func (s *PrismOrdersJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *PrismOrdersJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *PrismOrdersJournal) matches(label string) []int {
	ids := []int{}
	for k, r := range s.rows {
		if r.Label == label {
			ids = append(ids, k)
		}
	}
	return ids
}
func (s *PrismOrdersJournal) exclude(i int) {
	copy(s.rows[i:], s.rows[i+1:])
	s.rows[len(s.rows)-1] = Reading{}
	s.rows = s.rows[:len(s.rows)-1]
}
func (s *PrismOrdersJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *PrismOrdersJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measurePrismOrders(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	positions := s.matches(label)
	if len(positions) >= 2 {
		s.exclude(positions[0])
	}
	s.retain(label, raw, score)
	return s.view("")
}
func (s *PrismOrdersJournal) Command(label, raw string) Packet {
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
