package main

import (
	"fmt"
	"strings"
	"unicode"
)

func readCaptionJackets(raw string) []string {

	first, last := map[rune]int{}, map[rune]int{}
	var order []rune
	for i, s := range records(raw) {
		chars := []rune(s)
		for j := 0; j+2 < len(chars); j++ {
			r := chars[j+1]
			if chars[j] != '{' || chars[j+2] != '}' || !unicode.IsLetter(r) {
				continue
			}
			if _, ok := first[r]; !ok {
				order = append(order, r)
				first[r] = i + 1
			}
			last[r] = i + 1
		}
	}
	var out []string
	for _, r := range order {
		out = append(out, fmt.Sprintf("%c:%d:%d", r, first[r], last[r]))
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
