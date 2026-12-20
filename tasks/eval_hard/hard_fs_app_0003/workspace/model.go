package main

import (
	"sort"
	"strings"
)

type job struct {
	Done bool
	Need map[string]bool
}
type model struct{ Jobs map[string]job }

func seed() model {
	return model{map[string]job{"mix": {false, map[string]bool{}}, "fire": {false, map[string]bool{"mix": true}}, "glaze": {false, map[string]bool{"fire": true}}, "pack": {false, map[string]bool{}}}}
}
func ready(s model, x job) bool {
	for p := range x.Need {
		if !s.Jobs[p].Done {
			return false
		}
	}
	return true
}
func reaches(s model, from, to string, seen map[string]bool) bool {
	if from == to {
		return true
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	for p := range s.Jobs[from].Need {
		if p == to {
			return true
		}
	}
	return false
}
func rows(s model) []string {
	keys := []string{}
	for k := range s.Jobs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	r := []string{}
	for _, k := range keys {
		x := s.Jobs[k]
		ds := []string{}
		for d := range x.Need {
			if !s.Jobs[d].Done {
				ds = append(ds, d)
			}
		}
		sort.Strings(ds)
		deps := strings.Join(ds, ",")
		if deps == "" {
			deps = "-"
		}
		st := "blocked"
		if x.Done {
			st = "done"
		} else if ready(s, x) {
			st = "ready"
		}
		r = append(r, k+": "+st+" <- "+deps)
	}
	return r
}
func apply(s *model, p []string) bool {
	if len(p) < 2 {
		return false
	}
	x, ok := s.Jobs[p[1]]
	if !ok || x.Done {
		return false
	}
	switch p[0] {
	case "fire!":
		if len(p) != 2 || !ready(*s, x) {
			return false
		}
		x.Done = true
	case "need", "unneed":
		if len(p) != 3 {
			return false
		}
		if _, ok := s.Jobs[p[2]]; !ok {
			return false
		}
		if p[0] == "need" {
			if x.Need[p[2]] || reaches(*s, p[2], p[1], map[string]bool{}) {
				return false
			}
			x.Need[p[2]] = true
		} else {
			if !x.Need[p[2]] {
				return false
			}
			delete(x.Need, p[2])
		}
	default:
		return false
	}
	s.Jobs[p[1]] = x
	return true
}
