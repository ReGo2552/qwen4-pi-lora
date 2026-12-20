package main

import (
	"fmt"
	"strconv"
)

type tank struct{ Liters, Capacity int }
type model struct{ T map[string]tank }

var names = []string{"A", "B", "C"}

func seed() model { return model{map[string]tank{"A": {7, 8}, "B": {1, 5}, "C": {0, 4}}} }
func rows(s model) []string {
	r := []string{}
	n := 0
	for _, k := range names {
		v := s.T[k]
		n += v.Liters
		r = append(r, fmt.Sprintf("%s liters=%d/%d", k, v.Liters, v.Capacity))
	}
	return append(r, fmt.Sprintf("total=%d", n))
}
func apply(s *model, p []string) bool {
	if len(p) < 3 {
		return false
	}
	k := p[1]
	a, ok := s.T[k]
	if !ok {
		return false
	}
	n, e := strconv.Atoi(p[len(p)-1])
	if e != nil || n < 0 {
		return false
	}
	switch p[0] {
	case "fill":
		if len(p) != 3 || n == 0 || n > a.Capacity-a.Liters {
			return false
		}
		a.Liters += n
	case "pour":
		if len(p) != 4 || p[2] == k || n == 0 {
			return false
		}
		b, ok := s.T[p[2]]
		if !ok || n > a.Liters || n > b.Capacity-b.Liters {
			return false
		}
		a.Liters -= n
		b.Liters += n
		s.T[p[2]] = b
	case "cap":
		if len(p) != 3 {
			return false
		}
		a.Capacity = n
		if a.Liters > n {
			rem := a.Liters - n
			a.Liters = n
			for _, id := range []string{"C", "B", "A"} {
				if id == k {
					continue
				}
				v := s.T[id]
				inc := min(rem, v.Capacity-v.Liters)
				v.Liters += inc
				s.T[id] = v
				rem -= inc
			}
			if rem != 0 {
				a.Liters = n
			}
		}
	default:
		return false
	}
	s.T[k] = a
	return true
}
