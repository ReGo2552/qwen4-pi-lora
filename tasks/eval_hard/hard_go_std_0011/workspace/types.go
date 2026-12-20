package main

import (
	"errors"
	"fmt"
	"sort"
)

type Op struct {
	Kind, Store, Other, Lot string
	Qty                     int
}
type Batch struct {
	Optional bool
	Ops      []Op
}
type Input struct{ Batches []Batch }
type Output struct{ Events, Balances []string }
type stock struct {
	born   map[string]int
	box    map[string]map[string]int
	events []string
}

func newStock() *stock { return &stock{map[string]int{}, map[string]map[string]int{}, []string{}} }
func (s *stock) copy() *stock {
	n := newStock()
	for l, v := range s.born {
		n.born[l] = v
	}
	for k, lots := range s.box {
		n.box[k] = lots
	}
	n.events = append(n.events, s.events...)
	return n
}
func (s *stock) add(store, lot string, qty int) {
	if s.box[store] == nil {
		s.box[store] = map[string]int{}
	}
	s.box[store][lot] += qty
}
func (s *stock) lots(store string) []string {
	lots := []string{}
	for l, q := range s.box[store] {
		if q > 0 {
			lots = append(lots, l)
		}
	}
	sort.Slice(lots, func(i, j int) bool { return lots[i] < lots[j] })
	return lots
}
func (s *stock) take(store, dest string, qty int, kind string) error {
	for _, l := range s.lots(store) {
		n := s.box[store][l]
		if n > qty {
			n = qty
		}
		s.box[store][l] -= n
		if dest != "" {
			s.add(dest, l, n)
		}
		s.events = append(s.events, fmt.Sprintf("%s:%s:%s:%d", kind, store, l, n))
		qty -= n
		if qty == 0 {
			return nil
		}
	}
	return errors.New("insufficient stock")
}
