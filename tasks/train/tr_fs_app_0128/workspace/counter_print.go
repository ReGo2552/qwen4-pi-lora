package main

import (
	"strings"
	"unicode"
)

func readCounterPrint(raw string) []string {

	var out []string
	for _, s := range records(raw) {
		text := []rune(s)
		var caps, low []rune
		for _, r := range text {
			if unicode.IsUpper(r) {
				caps = append(caps, r)
			} else if unicode.IsLower(r) {
				low = append(low, r)
			}
		}
		for i, r := range text {
			if unicode.IsUpper(r) {
				text[i] = caps[len(caps)-1]
				caps = caps[:len(caps)-1]
			} else if unicode.IsLower(r) {
				text[i] = low[0]
				low = low[1:]
			}
		}
		out = append(out, string(text))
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
