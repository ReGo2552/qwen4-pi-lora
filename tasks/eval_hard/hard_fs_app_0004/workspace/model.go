package main

import (
	"fmt"
	"sort"
	"strconv"
)

type model struct {
	N      int
	Gauges map[string]map[int]int
}

func seed() model { return model{2, map[string]map[int]int{"north": {}, "south": {}}} }
func rows(s model) []string {
	out := []string{}
	for _, id := range []string{"north", "south"} {
		v := s.Gauges[id]
		mins := []int{}
		for k := range v {
			mins = append(mins, k)
		}
		sort.Ints(mins)
		if len(mins) > s.N {
			mins = mins[:s.N]
		}
		if len(mins) == 0 {
			out = append(out, id+" n=0 median=- span=-")
			continue
		}
		vals := []int{}
		for _, m := range mins {
			vals = append(vals, v[m])
		}
		sort.Ints(vals)
		out = append(out, fmt.Sprintf("%s n=%d median=%d span=%d..%d", id, len(mins), vals[len(vals)/2], mins[0], mins[len(mins)-1]))
	}
	return append(out, fmt.Sprintf("window=%d", s.N))
}
func apply(s *model, p []string) bool {
	if len(p) < 2 {
		return false
	}
	if p[0] == "window" {
		n, e := strconv.Atoi(p[1])
		if len(p) != 2 || e != nil || n < 1 || n > 8 {
			return false
		}
		s.N = n
		return true
	}
	series, ok := s.Gauges[p[1]]
	if !ok || len(p) < 3 {
		return false
	}
	m, e := strconv.Atoi(p[2])
	if e != nil || m < 0 {
		return false
	}
	switch p[0] {
	case "sample":
		if len(p) != 4 {
			return false
		}
		v, e := strconv.Atoi(p[3])
		if e != nil {
			return false
		}
		series[m] = v
	case "erase":
		if len(p) != 3 {
			return false
		}
		if _, ok := series[m]; !ok {
			return false
		}
		delete(series, m)
	default:
		return false
	}
	return true
}
