package main

import (
	"strings"
	"sync"
)

// Reading is a published Чересстрочная открытка observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"lens_stripe_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// LensStripeJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type LensStripeJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *LensStripeJournal {
	return &LensStripeJournal{rows: []Reading{}}
}
func (s *LensStripeJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *LensStripeJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}
func (s *LensStripeJournal) last(label string) int {
	for i := 0; i < len(s.rows); i++ {
		if s.rows[i].Label == label {
			return i
		}
	}
	return -1
}
func (s *LensStripeJournal) exclude(i int) {
	copy(s.rows[i:], s.rows[i+1:])
	s.rows[len(s.rows)-1] = Reading{}
	s.rows = s.rows[:len(s.rows)-1]
}
func (s *LensStripeJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *LensStripeJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureLensStripe(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *LensStripeJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	if i := s.last(label); i >= 0 {
		s.exclude(i)
		s.counter++
	}
	return s.view(memo)
}
