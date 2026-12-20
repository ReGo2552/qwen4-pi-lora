package main

import (
	"fmt"
	"sort"
	"strconv"
)

type folder struct {
	Parent string
	Cap    int
	Files  map[string]int
}
type model struct{ Folders map[string]folder }

func seed() model {
	return model{map[string]folder{"root": {"-", 12, map[string]int{}}, "notes": {"root", 8, map[string]int{}}, "art": {"root", 8, map[string]int{}}}}
}
func used(s model) map[string]int {
	v := map[string]int{}
	for id, f := range s.Folders {
		sum := 0
		for _, n := range f.Files {
			sum += n
		}
		for k := id; k != "-"; k = s.Folders[k].Parent {
			v[k] += sum
		}
	}
	return v
}
func rows(s model) []string {
	ids := []string{}
	for k := range s.Folders {
		ids = append(ids, k)
	}
	sort.Strings(ids)
	u := used(s)
	out := []string{}
	for _, k := range ids {
		f := s.Folders[k]
		out = append(out, fmt.Sprintf("%s used=%d/%d parent=%s", k, u[k], f.Cap, f.Parent))
	}
	return out
}
func apply(s *model, p []string) bool {
	if len(p) < 3 {
		return false
	}
	f, ok := s.Folders[p[1]]
	if !ok {
		return false
	}
	switch p[0] {
	case "mkdir":
		if len(p) != 4 || p[2] == "-" {
			return false
		}
		n, e := strconv.Atoi(p[3])
		if e != nil || n < 0 {
			return false
		}
		if _, exists := s.Folders[p[2]]; exists {
			return false
		}
		s.Folders[p[2]] = folder{p[1], n, map[string]int{}}
	case "put":
		if len(p) != 4 {
			return false
		}
		n, e := strconv.Atoi(p[3])
		if e != nil || n < 0 {
			return false
		}
		totals := used(*s)
		delta := n
		for k := p[1]; k != "-"; k = "-" {
			if delta > s.Folders[k].Cap-totals[k] {
				return false
			}
		}
		f.Files[p[2]] = n
	case "rm":
		if len(p) != 3 {
			return false
		}
		if _, exists := f.Files[p[2]]; !exists {
			return false
		}
		delete(f.Files, p[2])
	default:
		return false
	}
	return true
}
