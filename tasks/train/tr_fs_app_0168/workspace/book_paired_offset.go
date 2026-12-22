package main

import (
	"strings"
	"sync"

	"strconv"
)

// Reading is a published Переходящие лунки observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"skins_pot_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// SkinsPotJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type SkinsPotJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *SkinsPotJournal {
	return &SkinsPotJournal{rows: []Reading{}}
}
func (s *SkinsPotJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *SkinsPotJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *SkinsPotJournal) matches(label string) []int {
	ids := []int{}
	for k, r := range s.rows {
		if r.Label == label {
			ids = append(ids, k)
		}
	}
	return ids
}
func (s *SkinsPotJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *SkinsPotJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureSkinsPot(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *SkinsPotJournal) Command(label, raw string) Packet {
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
