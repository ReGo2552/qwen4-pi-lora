package main

import (
	"strconv"
	"strings"
)

func crossedRibbons(source string) string {
	p := linesOf(source)
	if len(p) != 2 {
		return "invalid"
	}
	a, b := strings.Fields(p[0]), strings.Fields(p[1])
	if len(a) == 0 || len(a) != len(b) {
		return "invalid"
	}
	ix := map[string]int{}
	for j, s := range a {
		if _, ok := ix[s]; ok {
			return "invalid"
		}
		ix[s] = j
	}
	order := []int{}
	n := 0
	for _, s := range b {
		v, ok := ix[s]
		if !ok {
			return "invalid"
		}
		delete(ix, s)
		for _, u := range order {
			if u < v {
				n++
			}
		}
		order = append(order, v)
	}
	return strconv.Itoa(n)
}

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
