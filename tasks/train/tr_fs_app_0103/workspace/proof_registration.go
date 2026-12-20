package main

import (
	"fmt"
	"strings"
)

func readProofRegistration(raw string) []string {

	ls := records(raw)
	if len(ls) != 2 {
		return nil
	}
	a, b := []rune(ls[0]), []rune(ls[1])
	n := len(a)
	if n == 0 || len(b) != n {
		return nil
	}
	var out []string
	best := -2*n - 1
	for offset := 0; offset < n; offset++ {
		same, other := 0, 0
		for i, x := range a {
			y := b[(i+n-offset)%n]
			if x == '.' || y == '.' {
				continue
			}
			if x == y {
				same++
			} else {
				other++
			}
		}
		score := same - 2*other
		if score > best {
			out = nil
			best = score
		}
		if score == best {
			out = append(out, fmt.Sprintf("%d:%d/%d", offset, same, other))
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
