package main

import (
	"fmt"
)

func reaches(g map[string][]string, start, end string) bool {
	todo := []string{start}
	seen := map[string]bool{}
	for len(todo) > 0 {
		x := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if x == end {
			return true
		}
		if seen[x] {
			continue
		}
		seen[x] = true
		if x == start {
			todo = append(todo, g[x]...)
		}
	}
	return false
}
func order(ns []string, g map[string][]string) []string {
	degree := map[string]int{}
	for _, ls := range g {
		for _, b := range ls {
			degree[b]++
		}
	}
	out := []string{}
	for len(out) < len(ns) {
		found := ""
		for _, n := range ns {
			if degree[n] == 0 {
				found = n
			}
		}
		if found == "" {
			break
		}
		out = append(out, found)
		degree[found] = -1
		for _, b := range g[found] {
			degree[b]--
		}
	}
	return out
}
func Solve(in Input) (Output, error) {
	names, m, e := votes(in)
	if e != nil {
		return Output{}, e
	}
	graph := map[string][]string{}
	locked := []string{}
	for _, edge := range edges(names, m) {
		if reaches(graph, edge.lose, edge.win) {
			continue
		}
		graph[edge.win] = append(graph[edge.win], edge.lose)
		locked = append(locked, fmt.Sprintf("%s>%s:%d", edge.win, edge.lose, edge.margin))
	}
	return Output{locked, order(names, graph)}, nil
}
