package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readStairCount(raw string) []string {

	ns := numbers(raw)
	var out []string
	for i := 0; i < len(ns); {
		j := i + 1
		for j < len(ns) && ns[j] >= ns[j-1] {
			j++
		}
		out = append(out, fmt.Sprintf("%d-%d:%d", i+1, j, ns[j-1]-ns[i]))
		i = j
	}
	return out

}

func numbers(s string) []int {
	var out []int
	for _, p := range strings.Fields(s) {
		if value, err := strconv.Atoi(p); err == nil {
			out = append(out, value)
		}
	}
	return out
}
