package main

import (
	"errors"
	"sort"
)

type Input struct {
	Pages, BreakBefore   []string
	Sizes                []int
	RightBinding, Tumble bool
}
type Sheet struct {
	Signature, Leaf int
	Front, Back     [2]string
}
type Output = []Sheet

func sections(in Input) ([][]string, error) {
	if len(in.Pages) > 500 {
		return nil, errors.New("too many pages")
	}
	known := map[string]bool{}
	for _, p := range in.Pages {
		if p == "" || p == "_" || known[p] {
			return nil, errors.New("page label")
		}
		known[p] = true
	}
	starts := map[string]bool{}
	for _, p := range in.BreakBefore {
		if !known[p] {
			return nil, errors.New("unknown section")
		}
		starts[p] = true
	}
	var parts [][]string
	for _, p := range in.Pages {
		if len(parts) == 0 || starts[p] {
			parts = append(parts, []string{})
		}
		i := len(parts) - 1
		parts[i] = append(parts[i], p)
	}
	return parts, nil
}
func choices(raw []int) ([]int, error) {
	xs := []int{}
	seen := map[int]bool{}
	for _, x := range raw {
		if x < 4 || x > 32 || x%4 != 0 {
			return nil, errors.New("invalid capacity")
		}
		if !seen[x] {
			seen[x] = true
			xs = append(xs, x)
		}
	}
	if len(xs) == 0 {
		return nil, errors.New("no capacities")
	}
	sort.Sort(sort.Reverse(sort.IntSlice(xs)))
	return xs, nil
}
