package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readFeedRacks(raw string) []string {

	var names []string
	var lens []int
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		n, e := strconv.Atoi(p[1])
		if e != nil || n < 1 || n > 250 {
			continue
		}
		names = append(names, p[0])
		lens = append(lens, n)
	}
	var out []string
	tick := 0
	for len(out) < len(lens) {
		for i, left := range lens {
			tick++
			if left == 0 {
				continue
			}
			lens[i]--
			if lens[i] == 0 {
				out = append(out, fmt.Sprintf("%s@%d", names[i], tick))
			}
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
