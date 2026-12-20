package main

import (
	"sort"
)

func edges(ns []string, m map[string]map[string]int) []victory {
	out := []victory{}
	for _, a := range ns {
		for _, b := range ns {
			win := m[a][b]
			lose := m[b][a]
			if win > lose {
				out = append(out, victory{a, b, win - lose, win})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.margin != b.margin {
			return a.margin > b.margin
		}
		if a.support != b.support {
			return a.support < b.support
		}
		if a.win != b.win {
			return a.win < b.win
		}
		return a.lose < b.lose
	})
	return out
}
