package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readBridgeBook(raw string) []string {

	clock, n := 0, 0
	var out []string
	for _, line := range records(raw) {
		v := numbers(line)
		if len(v) != 2 || v[0] < 0 || v[1] <= 0 {
			continue
		}
		a := max(clock, v[0])
		b := a + v[1]
		out = append(out, fmt.Sprintf("%d-%d", a, b))
		n++
		clock = b
		if n%2 == 1 {
			clock += 3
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

func numbers(s string) []int {
	var out []int
	for _, p := range strings.Fields(s) {
		if value, err := strconv.Atoi(p); err == nil {
			out = append(out, value)
		}
	}
	return out
}
