package main

import (
	"strings"
)

func readMenuPeriods(raw string) []string {

	seen := map[[2]string]int{}
	var out []string
	for _, s := range records(raw) {
		a, b, ok := strings.Cut(s, ":")
		a = strings.TrimSpace(a)
		b = strings.TrimSpace(b)
		if !ok || a == "" || b == "" {
			continue
		}
		k := [2]string{a, b}
		seen[k]++
		if seen[k] >= 2 {
			out = append(out, a+":"+b)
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
