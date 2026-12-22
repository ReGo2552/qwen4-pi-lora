package main

import (
	"strconv"
	"strings"
)

// measureVerseElision computes the verse-elision reading before publication.
func measureVerseElision(raw string) int {

	sum := 0
	ends := false
	for _, p := range strings.Fields(strings.ToLower(raw)) {
		w, count, ok := strings.Cut(p, ":")
		n, err := strconv.Atoi(count)
		if !ok || err != nil || n < 1 || w == "" {
			continue
		}
		sum += n
		if ends && strings.ContainsRune("aeiou", rune(w[0])) {
			sum--
		}
		ends = strings.ContainsRune("aeiou", rune(w[len(w)-1]))
	}
	return sum
}
