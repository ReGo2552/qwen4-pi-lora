package racks

import (
	"fmt"
	"sort"
	"strings"
)

const MaxUnits = 1000000

type Rack struct {
	ID       string         `json:"id"`
	Label    string         `json:"label"`
	Capacity int            `json:"capacity"`
	Stock    map[string]int `json:"stock"`
}
type Leg struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Item  string `json:"item"`
	Units int    `json:"units"`
}
type Ticket struct {
	ID   string `json:"id"`
	Legs []Leg  `json:"legs"`
}
type Ledger struct {
	origin map[string]Rack
	live   map[string]Rack
	log    []Ticket
	cursor int
}

func validID(s string) bool { return s != "" && strings.TrimSpace(s) == s }
func copyRack(r Rack) Rack {
	m := map[string]int{}
	for k, n := range r.Stock {
		m[k] = n
	}
	r.Stock = m
	return r
}
func copyRacks(m map[string]Rack) map[string]Rack {
	out := map[string]Rack{}
	for k, r := range m {
		out[k] = copyRack(r)
	}
	return out
}
func copyTicket(v Ticket) Ticket { return v }
func (r Rack) Used() int {
	sum := 0
	for _, u := range r.Stock {
		sum += u
	}
	return sum
}
func (r Rack) Free() int { return r.Capacity - r.Used() }
func (r Rack) Check() error {
	if !validID(r.ID) || !validID(r.Label) {
		return fmt.Errorf("invalid rack identity")
	}
	if r.Capacity < 0 || r.Capacity > MaxUnits {
		return fmt.Errorf("capacity out of range")
	}
	total := 0
	for sku, n := range r.Stock {
		if !validID(sku) || n <= 0 || n > MaxUnits {
			return fmt.Errorf("invalid stock for %q", sku)
		}
		if n > r.Capacity-total {
			return fmt.Errorf("rack %q over capacity", r.ID)
		}
		total += n
	}
	return nil
}
func New(rows []Rack) (*Ledger, error) {
	base := map[string]Rack{}
	for i, r := range rows {
		if err := r.Check(); err != nil {
			return nil, fmt.Errorf("rack %d: %w", i, err)
		}
		if _, ok := base[r.ID]; ok {
			return nil, fmt.Errorf("duplicate rack %s", r.ID)
		}
		base[r.ID] = copyRack(r)
	}
	return &Ledger{origin: base, live: copyRacks(base), log: []Ticket{}}, nil
}
func (l *Ledger) Racks() []Rack { return sortedRacks(l.live) }
func sortedRacks(m map[string]Rack) []Rack {
	out := make([]Rack, 0, len(m))
	for _, r := range m {
		out = append(out, copyRack(r))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (l *Ledger) Find(id string) (Rack, bool) {
	r, ok := l.live[id]
	if !ok {
		return Rack{}, false
	}
	return copyRack(r), true
}
func (l *Ledger) Cursor() int { return l.cursor }
func (l *Ledger) History() []Ticket {
	res := make([]Ticket, 0, len(l.log))
	for _, v := range l.log {
		res = append(res, copyTicket(v))
	}
	return res
}
