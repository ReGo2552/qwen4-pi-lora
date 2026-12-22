package main

import (
	"strings"
	"sync"

	"sort"
)

// Reading is a published Слои шпона observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"grain_fold_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// GrainFoldJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type GrainFoldJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *GrainFoldJournal {
	return &GrainFoldJournal{rows: []Reading{}}
}
func (s *GrainFoldJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Amount < rows[j].Amount })
	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *GrainFoldJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}

func (s *GrainFoldJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *GrainFoldJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureGrainFold(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *GrainFoldJournal) Command(label, raw string) Packet {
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
	squashed := snap.Rows[:0]
	for _, r := range snap.Rows {
		if len(squashed) == 0 || r.Amount != squashed[len(squashed)-1].Amount {
			squashed = append(squashed, r)
		}
	}
	snap.Rows = squashed
	return snap

}
