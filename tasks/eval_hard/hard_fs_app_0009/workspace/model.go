package main

import (
	"sort"
	"strconv"
	"strings"
)

type model struct {
	Docs   map[string][]string
	Phrase []string
}

func seed() model {
	return model{map[string][]string{"note": {"red", "blue", "red", "blue", "red"}, "card": {"blue", "red", "red"}}, []string{"red"}}
}
func words(a []string) []string {
	r := []string{}
	for _, s := range a {
		r = append(r, strings.ToLower(s))
	}
	return r
}
func matches(a, p []string, i int) bool {
	for j, x := range p {
		if a[i+j] != x {
			return false
		}
	}
	return true
}
func rows(s model) []string {
	ids := []string{}
	for k := range s.Docs {
		ids = append(ids, k)
	}
	sort.Strings(ids)
	out := []string{}
	for _, k := range ids {
		doc := s.Docs[k]
		ps := []string{}
		for i := 0; i+len(s.Phrase) <= len(doc); i++ {
			if matches(doc, s.Phrase, i) {
				ps = append(ps, strconv.Itoa(i))
				i += len(s.Phrase) - 1
			}
		}
		if len(ps) > 0 {
			out = append(out, k+": "+strings.Join(ps, ","))
		}
	}
	return out
}
func apply(s *model, p []string) bool {
	if len(p) < 2 {
		return false
	}
	switch p[0] {
	case "write":
		if len(p) < 3 {
			return false
		}
		s.Docs[p[1]] = words(p[2:])
	case "remove":
		if len(p) != 2 {
			return false
		}
		if _, ok := s.Docs[p[1]]; !ok {
			return false
		}
		delete(s.Docs, p[1])
	case "find":
		s.Phrase = append([]string{}, p[1:]...)
	default:
		return false
	}
	return true
}
