package main

import (
	"strconv"
	"strings"
)

func readTheatreSquares(raw string) []string {

	var out []string
	for _, s := range records(raw) {
		last := false
		count := 0
		for _, c := range s {
			switch c {
			case '#':
				continue
			case 'P':
				if last {
					count++
				}
				last = true
			}
		}
		out = append(out, strconv.Itoa(count))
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
