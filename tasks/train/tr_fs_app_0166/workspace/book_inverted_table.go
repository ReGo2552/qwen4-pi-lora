package main

import (
	"strings"
	"sync"

	"sort"
)

// Reading is a published Rounders diamond observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"rounders_bases_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// RoundersBasesJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type RoundersBasesJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *RoundersBasesJournal {
	return &RoundersBasesJournal{rows: []Reading{}}
}
func (s *RoundersBasesJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Amount < rows[j].Amount })
	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *RoundersBasesJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}

func (s *RoundersBasesJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *RoundersBasesJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureRoundersBases(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *RoundersBasesJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()

	snap := s.view("")
	sort.SliceStable(snap.Rows, func(i, j int) bool {
		if snap.Rows[i].Amount == snap.Rows[j].Amount {
			return snap.Rows[i].Ticket < snap.Rows[j].Ticket
		}
		return snap.Rows[i].Amount > snap.Rows[j].Amount
	})
	return snap

}
