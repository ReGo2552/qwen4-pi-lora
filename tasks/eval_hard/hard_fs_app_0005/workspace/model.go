package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

var people = []string{"ada", "bo", "cy", "di"}

type receipt struct {
	Payer string
	Cents int
	Names []string
}
type model struct{ Bills map[string]receipt }

func seed() model { return model{map[string]receipt{}} }
func person(k string) bool {
	for _, p := range people {
		if p == k {
			return true
		}
	}
	return false
}
func rows(s model) []string {
	net := map[string]int{}
	for _, b := range s.Bills {
		net[b.Payer] += b.Cents
		for i, k := range b.Names {
			debit := b.Cents / len(b.Names)
			if i < b.Cents%len(b.Names) && k != b.Payer {
				debit++
			}
			net[k] -= debit
		}
	}
	r := []string{}
	for _, k := range people {
		r = append(r, fmt.Sprintf("%s net=%d", k, net[k]))
	}
	return append(r, fmt.Sprintf("receipts=%d", len(s.Bills)))
}
func apply(s *model, p []string) bool {
	if len(p) < 2 {
		return false
	}
	_, exists := s.Bills[p[1]]
	switch p[0] {
	case "bill":
		if len(p) != 5 || exists || !person(p[2]) {
			return false
		}
		n, e := strconv.Atoi(p[3])
		if e != nil || n <= 0 {
			return false
		}
		ns := strings.Split(p[4], ",")
		seen := map[string]bool{}
		for _, k := range ns {
			if !person(k) || seen[k] {
				return false
			}
			seen[k] = true
		}
		sort.Sort(sort.Reverse(sort.StringSlice(ns)))
		s.Bills[p[1]] = receipt{p[2], n, ns}
	case "void":
		if len(p) != 2 || !exists {
			return false
		}
		delete(s.Bills, p[1])
	default:
		return false
	}
	return true
}
