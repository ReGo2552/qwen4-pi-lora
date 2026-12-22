package main

import (
	"strings"
	"sync"

	"strconv"
)

// Reading is a published Повторный триггер осциллографа observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"scope_holdoff_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// ScopeHoldoffJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type ScopeHoldoffJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *ScopeHoldoffJournal {
	return &ScopeHoldoffJournal{rows: []Reading{}}
}
func (s *ScopeHoldoffJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *ScopeHoldoffJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *ScopeHoldoffJournal) matches(label string) []int {
	ids := []int{}
	for k, r := range s.rows {
		if r.Label == label {
			ids = append(ids, k)
		}
	}
	return ids
}
func (s *ScopeHoldoffJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *ScopeHoldoffJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureScopeHoldoff(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *ScopeHoldoffJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	indices := s.matches(label)
	value := 0
	if len(indices) > 1 {
		value = s.rows[indices[len(indices)-1]].Amount - s.rows[indices[0]].Amount
	}
	memo = strconv.Itoa(value)
	return s.view(memo)
}
