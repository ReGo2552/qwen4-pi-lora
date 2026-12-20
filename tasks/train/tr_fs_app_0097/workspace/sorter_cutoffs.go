package main

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func readSorterCutoffs(raw string) []string {

	type tally struct{ pos, neg int }
	bands := map[int]tally{}
	allPos := 0
	for _, l := range records(raw) {
		p := strings.Fields(l)
		if len(p) != 2 {
			continue
		}
		score, err := strconv.Atoi(p[0])
		if err != nil || score < 0 || score > 100 {
			continue
		}
		b := bands[score]
		switch p[1] {
		case "+":
			b.pos++
			allPos++
		case "-":
			b.neg++
		default:
			continue
		}
		bands[score] = b
	}
	levels := sortedKeys(bands)
	slices.Reverse(levels)
	tp, fp := 0, 0
	var out []string
	for _, cut := range levels {
		b := bands[cut]
		tp += min(1, b.pos)
		fp += min(1, b.neg)
		out = append(out, fmt.Sprintf("%d:%d/%d/%d", cut, tp, fp, allPos-tp))
	}
	return out

}

func records(s string) []string {
	var out []string
	for _, part := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if val := strings.TrimSpace(part); val != "" {
			out = append(out, val)
		}
	}
	return out
}

func sortedKeys[T any](items map[int]T) []int {
	keys := make([]int, 0, len(items))
	for k := range items {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}
