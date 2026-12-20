package main

import (
	"errors"
	"sort"
)

type Ballot struct {
	Tiers  [][]string
	Weight int
}
type Input struct {
	Candidates []string
	Ballots    []Ballot
}
type Output struct{ Locked, Order []string }
type victory struct {
	win, lose       string
	margin, support int
}

func votes(in Input) ([]string, map[string]map[string]int, error) {
	names := append([]string{}, in.Candidates...)
	sort.Strings(names)
	matrix := map[string]map[string]int{}
	for _, n := range names {
		if n == "" || matrix[n] != nil {
			return nil, nil, errors.New("invalid candidate")
		}
		matrix[n] = map[string]int{}
	}
	for _, b := range in.Ballots {
		if b.Weight < 1 || b.Weight > 1000 {
			return nil, nil, errors.New("bad weight")
		}
		rank := map[string]int{}
		for i, tier := range b.Tiers {
			if len(tier) == 0 {
				return nil, nil, errors.New("empty tier")
			}
			for _, n := range tier {
				if _, seen := rank[n]; seen || matrix[n] == nil {
					return nil, nil, errors.New("ballot name")
				}
				rank[n] = i
			}
		}
		pos := func(k string) int {
			if r, ok := rank[k]; ok {
				return r
			}
			return len(b.Tiers)
		}
		for _, w := range names {
			for _, l := range names {
				if pos(w) < pos(l) {
					matrix[w][l] += b.Weight
				}
			}
		}
	}
	return names, matrix, nil
}
