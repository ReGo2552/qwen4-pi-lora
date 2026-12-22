package main

import (
	"strings"
	"sync"

	"sort"
	"strconv"
)

// Reading is a published Costume continuity marks observation. Its ticket survives list reordering.
type Reading struct {
	Ticket int    `json:"ticket"`
	Label  string `json:"label"`
	Source string `json:"source"`
	Amount int    `json:"scene_button_value"`
}
type Packet struct {
	Rows    []Reading `json:"rows"`
	Version int       `json:"version"`
	Note    string    `json:"note"`
}

// SceneButtonJournal is shared by the embedded page and JSON/SSE endpoints.
// A read always copies the slice so encoders never see another handler mutate it.
type SceneButtonJournal struct {
	mu      sync.RWMutex
	counter int
	serial  int
	rows    []Reading
}

func newStore() *SceneButtonJournal {
	return &SceneButtonJournal{rows: []Reading{}}
}
func (s *SceneButtonJournal) view(note string) Packet {
	rows := make([]Reading, len(s.rows))
	copy(rows, s.rows)

	return Packet{Rows: rows, Version: s.counter, Note: note}
}
func (s *SceneButtonJournal) Snapshot() Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view("")
}

func (s *SceneButtonJournal) retain(label, raw string, score int) {
	s.serial++
	s.counter++
	s.rows = append(s.rows, Reading{Ticket: s.serial, Label: label, Source: raw, Amount: score})
}
func (s *SceneButtonJournal) Capture(label, raw string) Packet {
	label = strings.TrimSpace(label)
	if label == "" {
		return s.Snapshot()
	}
	score := measureSceneButton(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retain(label, raw, score)
	return s.view("")
}
func (s *SceneButtonJournal) Command(label, raw string) Packet {
	label = strings.TrimSpace(label)
	s.mu.Lock()
	defer s.mu.Unlock()
	memo := ""
	list := append([]Reading{}, s.rows...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Label < list[j].Label })
	lines := make([]string, 0, len(list))
	for _, item := range list {
		lines = append(lines, item.Label+"\t"+strconv.Itoa(item.Amount))
	}
	memo = strings.Join(lines, "\n")
	return s.view(memo)
}
