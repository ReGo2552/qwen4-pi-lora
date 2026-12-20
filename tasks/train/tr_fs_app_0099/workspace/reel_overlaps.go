package main

import (
	"strings"
)

func readReelOverlaps(raw string) []string {

	var acc []rune
	var out []string
	for _, line := range records(raw) {
		part := []rune(line)
		k := min(1, min(len(acc), len(part)))
		for k > 0 && string(acc[len(acc)-k:]) != string(part[:k]) {
			k--
		}
		acc = append(acc, part[k:]...)
		out = append(out, string(acc))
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
