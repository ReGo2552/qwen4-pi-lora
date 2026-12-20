package racks

import (
	"fmt"
	"sort"
)

type balance struct{ loc, item string }

func validateLeg(m map[string]Rack, x Leg) error {
	if !validID(x.Item) {
		return fmt.Errorf("invalid item %q", x.Item)
	}
	if x.From == x.To {
		return fmt.Errorf("identical endpoints")
	}
	if _, ok := m[x.From]; !ok {
		return fmt.Errorf("unknown source %q", x.From)
	}
	if _, ok := m[x.To]; !ok {
		return fmt.Errorf("unknown destination %q", x.To)
	}
	if x.Units <= 0 || x.Units > MaxUnits {
		return fmt.Errorf("invalid units %d", x.Units)
	}
	return nil
}
func settle(m map[string]Rack, legs []Leg) (map[string]Rack, error) {
	if len(legs) == 0 || len(legs) > 10000 {
		return nil, fmt.Errorf("invalid leg count")
	}
	delta := map[balance]int64{}
	touched := map[string]bool{}
	for i, x := range legs {
		if err := validateLeg(m, x); err != nil {
			return nil, fmt.Errorf("leg %d: %w", i, err)
		}
		delta[balance{x.From, x.Item}] -= int64(x.Units)
		delta[balance{x.To, x.Item}] += int64(x.Units)
		if int64(m[x.From].Stock[x.Item])+delta[balance{x.From, x.Item}] < 0 || m[x.To].Free() < x.Units {
			return nil, fmt.Errorf("leg %d exceeds current space or stock", i)
		}
		touched[x.From] = true
		touched[x.To] = true
	}
	next := copyRacks(m)
	for k, d := range delta {
		r := next[k.loc]
		v := int64(r.Stock[k.item]) + d
		if v < 0 || v > MaxUnits {
			return nil, fmt.Errorf("invalid ending balance for %s/%s", k.loc, k.item)
		}
		if v == 0 {
			delete(r.Stock, k.item)
		} else {
			r.Stock[k.item] = int(v)
		}
	}
	keys := make([]string, 0, len(touched))
	for k := range touched {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := next[k].Check(); err != nil {
			return nil, err
		}
	}
	return next, nil
}
func (l *Ledger) Preview(t Ticket) ([]Rack, error) {
	if !validID(t.ID) {
		return nil, fmt.Errorf("invalid ticket ID")
	}
	for _, x := range l.log[:l.cursor] {
		if x.ID == t.ID {
			return nil, fmt.Errorf("ticket already applied")
		}
	}
	m, err := settle(l.live, t.Legs)
	if err != nil {
		return nil, err
	}
	return sortedRacks(m), nil
}
func (l *Ledger) Apply(t Ticket) error {
	if !validID(t.ID) {
		return fmt.Errorf("invalid ticket ID")
	}
	for _, p := range l.log[:l.cursor] {
		if p.ID == t.ID {
			return fmt.Errorf("ticket already applied: %s", t.ID)
		}
	}
	next, err := settle(l.live, t.Legs)
	if err != nil {
		return err
	}
	l.log = append(l.log, copyTicket(t))
	l.cursor++
	l.live = next
	return nil
}
func (l *Ledger) Move(id string, x Leg) error { return l.Apply(Ticket{ID: id, Legs: []Leg{x}}) }
