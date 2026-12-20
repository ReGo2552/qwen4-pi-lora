package main

import (
	"fmt"
	"sort"
	"strconv"
)

var clubs = []string{"ash", "elm", "fir", "oak"}

type game struct {
	A, B   string
	GA, GB int
}
type model struct{ Games map[string]game }

func seed() model { return model{map[string]game{}} }
func club(v string) bool {
	for _, c := range clubs {
		if c == v {
			return true
		}
	}
	return false
}

type stat struct{ P, D, F int }

func rows(s model) []string {
	m := map[string]stat{}
	for _, g := range s.Games {
		a, b := m[g.A], m[g.B]
		a.F += g.GA
		b.F += g.GB
		a.D += g.GA - g.GB
		b.D += g.GB - g.GA
		switch {
		case g.GA == g.GB:
			a.P++
			b.P++
		case g.GA > g.GB:
			a.P += 3
		default:
			b.P += 3
		}
		m[g.A] = a
		m[g.B] = b
	}
	ids := append([]string(nil), clubs...)
	sort.Slice(ids, func(i, j int) bool {
		a, b := m[ids[i]], m[ids[j]]
		if a.P != b.P {
			return a.P > b.P
		}
		if a.D != b.D {
			return a.D > b.D
		}
		if a.F != b.F {
			return a.F < b.F
		}
		return ids[i] < ids[j]
	})
	r := []string{}
	for _, id := range ids {
		a := m[id]
		r = append(r, fmt.Sprintf("%s pts=%d gd=%d gf=%d", id, a.P, a.D, a.F))
	}
	return r
}
func apply(s *model, p []string) bool {
	if len(p) < 3 {
		return false
	}
	a, b := p[1], p[2]
	if a == b || !club(a) || !club(b) {
		return false
	}
	pair := []string{a, b}
	sort.Strings(pair)
	key := a + "/" + b
	switch p[0] {
	case "score":
		if len(p) != 5 {
			return false
		}
		x, e := strconv.Atoi(p[3])
		y, f := strconv.Atoi(p[4])
		if e != nil || f != nil || x < 0 || y < 0 || x > 99 || y > 99 {
			return false
		}
		s.Games[key] = game{a, b, x, y}
	case "cancel":
		if len(p) != 3 {
			return false
		}
		if _, ok := s.Games[key]; !ok {
			return false
		}
		delete(s.Games, key)
	default:
		return false
	}
	return true
}
