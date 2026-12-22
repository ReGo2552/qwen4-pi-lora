package main

import (
	"strings"
	"sync"

	"strconv"
)

// Reading is a published Соседи гравёра observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"open_disc_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// OpenDiscJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type OpenDiscJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *OpenDiscJournal {
	return &OpenDiscJournal{rows: []Reading{}}
}
func (s *OpenDiscJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *OpenDiscJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *OpenDiscJournal) matches(label string) []int {
	ids := []int{}
	for k, r := range s.rows {
		if r.Label == label {
			ids = append(ids, k)
		}
	}
	return ids
}
func (s *OpenDiscJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *OpenDiscJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureOpenDisc(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *OpenDiscJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	indices := s.matches(label)
	value := 0
	if len(indices) > 1 {
		value = s.rows[indices[len(indices)-1]].Amount - s.rows[0].Amount
	}
	memo = strconv.Itoa(value)
	return s.view(memo)
}
