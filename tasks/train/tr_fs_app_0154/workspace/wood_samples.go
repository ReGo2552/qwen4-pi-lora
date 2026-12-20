package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readWoodSamples(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	need := strings.Fields(ls[0])
	if len(need) == 0 {
		return nil
	}
	stock := map[string]int{}
	for _, s := range ls[1:] {
		seen := map[string]bool{}
		for _, x := range strings.Fields(s) {
			if !seen[x] {
				stock[x]++
			}
		}
	}
	n := stock[need[0]]
	for _, x := range need[1:] {
		n = min(n, stock[x])
	}
	out := []string{strconv.Itoa(n)}
	for _, x := range need {
		out = append(out, fmt.Sprintf("%s=%d", x, stock[x]-n))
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
