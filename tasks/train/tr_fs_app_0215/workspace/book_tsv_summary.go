package main

import (
	"strings"
	"sync"

	"sort"
	"strconv"
)

// Reading is a published Сокращение основы observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"warp_take_up_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// WarpTakeUpJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type WarpTakeUpJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *WarpTakeUpJournal {
	return &WarpTakeUpJournal{rows: []Reading{}}
}
func (s *WarpTakeUpJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *WarpTakeUpJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}

func (s *WarpTakeUpJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *WarpTakeUpJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureWarpTakeUp(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *WarpTakeUpJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	list := append([]Reading{}, s.rows...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Label < list[j].Label })
	lines := make([]string, 0, len(list))
	prev := ""
	for _, item := range list {
		if item.Label == prev {
			continue
		}
		prev = item.Label
		lines = append(lines, item.Label+"\t"+strconv.Itoa(item.Amount))
	}
	memo = strings.Join(lines, "\n")
	return s.view(memo)
}
