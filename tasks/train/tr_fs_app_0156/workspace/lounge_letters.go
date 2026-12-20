package main

import (
	"strings"
)

func readLoungeLetters(raw string) []string {

	lines := records(raw)
	var out []string
	for i := 1; i < len(lines); i++ {
		a, b := []rune(lines[i-1]), []rune(lines[i])
		v := "reset"
		if len(a) == len(b) && len(b) > 0 && string(a[:len(a)-1]) == string(b[1:]) {
			v = string(b[len(b)-1])
		}
		out = append(out, v)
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
