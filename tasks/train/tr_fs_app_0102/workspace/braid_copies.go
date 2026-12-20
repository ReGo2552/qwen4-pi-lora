package main

import (
	"fmt"
	"strings"
)

func readBraidCopies(raw string) []string {

	lines := records(raw)
	freq := map[string]int{}
	for _, s := range lines {
		freq[s]++
	}
	seen := map[string]int{}
	var out []string
	for _, s := range lines {
		seen[s]++
		if seen[s] > 1 {
			out = append(out, fmt.Sprintf("%s[%d]", s, seen[s]))
		} else {
			out = append(out, s)
		}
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
