package main

import (
	"strings"
	"sync"
)

// Reading is a published Энгармонические струны observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"harp_pedals_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// HarpPedalsJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type HarpPedalsJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
	locked  map[string]bool
}

func newStore() *HarpPedalsJournal {
	return &HarpPedalsJournal{rows: []Reading{}, locked: map[string]bool{}}
}
func (s *HarpPedalsJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *HarpPedalsJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}

func (s *HarpPedalsJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *HarpPedalsJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureHarpPedals(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, locked := range s.locked {
		if locked {
			return s.view("")
		}
	}
	s.retain(label, raw, score)
	return s.view("")
}
func (s *HarpPedalsJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	s.locked[label] = !s.locked[label]
	s.counter++
	if s.locked[label] {
		memo = "sealed"
	} else {
		memo = "open"
	}
	return s.view(memo)
}
