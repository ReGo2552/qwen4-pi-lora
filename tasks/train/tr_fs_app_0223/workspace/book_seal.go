package main

import (
	"strings"
	"sync"
)

// Reading is a published Half-normal listening patchbay observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"patch_normal_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// PatchNormalJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type PatchNormalJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
	locked  map[string]bool
}

func newStore() *PatchNormalJournal {
	return &PatchNormalJournal{rows: []Reading{}, locked: map[string]bool{}}
}
func (s *PatchNormalJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *PatchNormalJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}

func (s *PatchNormalJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *PatchNormalJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measurePatchNormal(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked[label] {
		return s.view("")
	}
	s.retain(label, raw, score)
	return s.view("")
}
func (s *PatchNormalJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	if _, exists := s.locked[label]; exists {
		s.locked[label] = !s.locked[label]
	}
	s.counter++
	if s.locked[label] {
		memo = "sealed"
	} else {
		memo = "open"
	}
	return s.view(memo)
}
