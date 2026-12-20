package main

import (
	"errors"
	"fmt"
	"sort"
)

func (s *stock) step(op Op) error {
	switch op.Kind {
	case "IN":
		if op.Qty <= 0 || op.Lot == "" || op.Store == "" {
			return errors.New("invalid delivery")
		}
		if _, ok := s.born[op.Lot]; ok {
			return errors.New("lot reused")
		}
		s.born[op.Lot] = len(s.born)
		s.add(op.Store, op.Lot, op.Qty)
		return nil
	case "MOVE", "USE":
		if op.Qty <= 0 || op.Store == "" {
			return errors.New("invalid removal")
		}
		dest := ""
		if op.Kind == "MOVE" {
			dest = op.Other
			if dest == "" || dest == op.Store {
				return errors.New("invalid destination")
			}
		}
		return s.take(op.Store, dest, op.Qty, op.Kind)
	case "RECALL":
		if _, ok := s.born[op.Lot]; !ok {
			return errors.New("unknown lot")
		}
		names := []string{}
		for k := range s.box {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			if q := s.box[k][op.Lot]; q > 0 {
				s.events = append(s.events, fmt.Sprintf("RECALL:%s:%s:%d", k, op.Lot, q))
				s.box[k][op.Lot] = q
			}
		}
		return nil
	default:
		return errors.New("unknown operation")
	}
}
