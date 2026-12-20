package main

import (
	"strconv"
	"strings"
	"unicode"
)

func readPaperVellum(raw string) []string {

	var out []string
	var pieces []string
	flush := func() {
		if len(pieces) == 0 {
			return
		}
		n := 0
		for _, w := range strings.FieldsFunc(strings.Join(pieces, " "), func(r rune) bool { return !unicode.IsLetter(r) }) {
			r := []rune(strings.ToLower(w))
			if len(r) > 1 && r[0] == r[len(r)-1] {
				n++
			}
		}
		out = append(out, strconv.Itoa(n))
		pieces = nil
	}
	for _, l := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			flush()
		} else {
			pieces = append(pieces, l)
		}
	}
	flush()
	return out

}
