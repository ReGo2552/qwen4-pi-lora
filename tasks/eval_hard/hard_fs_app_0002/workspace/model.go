package main

import (
	"fmt"
	"sort"
	"strconv"
)

type lot struct{ Qty, Expiry int }
type model struct {
	Lots   map[string]lot
	Issued int
}

func seed() model { return model{map[string]lot{"amber": {4, 5}, "lilac": {3, 2}}, 0} }
func order(s model) []string {
	v := []string{}
	for k := range s.Lots {
		v = append(v, k)
	}
	sort.Slice(v, func(i, j int) bool {
		x, y := s.Lots[v[i]], s.Lots[v[j]]
		if x.Expiry == y.Expiry {
			return v[i] < v[j]
		}
		return x.Expiry < y.Expiry
	})
	return v
}
func rows(s model) []string {
	a := []string{}
	for _, k := range order(s) {
		v := s.Lots[k]
		a = append(a, fmt.Sprintf("%s exp=%d qty=%d", k, v.Expiry, v.Qty))
	}
	return append(a, fmt.Sprintf("issued=%d", s.Issued))
}
func apply(s *model, p []string) bool {
	if len(p) < 2 {
		return false
	}
	switch p[0] {
	case "lot":
		if len(p) != 4 {
			return false
		}
		qty, e := strconv.Atoi(p[2])
		ex, f := strconv.Atoi(p[3])
		_, exists := s.Lots[p[1]]
		if exists || e != nil || f != nil || qty < 1 || ex < 1 {
			return false
		}
		s.Lots[p[1]] = lot{qty, ex}
	case "sweep":
		day, e := strconv.Atoi(p[1])
		if len(p) != 2 || e != nil || day < 0 {
			return false
		}
		for k, v := range s.Lots {
			if v.Expiry < day {
				delete(s.Lots, k)
			}
		}
	case "take":
		if len(p) != 3 {
			return false
		}
		day, e := strconv.Atoi(p[1])
		q, f := strconv.Atoi(p[2])
		if e != nil || f != nil || day < 0 || q <= 0 {
			return false
		}
		rem := q
		for _, k := range order(*s) {
			v := s.Lots[k]
			if v.Expiry < day {
				continue
			}
			n := min(v.Qty, rem)
			v.Qty -= n
			rem -= n
			if v.Qty == 0 {
				delete(s.Lots, k)
			} else {
				s.Lots[k] = v
			}
			if rem == 0 {
				break
			}
		}
		if rem != 0 {
			return false
		}
		s.Issued += q
	default:
		return false
	}
	return true
}
