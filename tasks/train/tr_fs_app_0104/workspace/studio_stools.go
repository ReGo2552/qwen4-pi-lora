package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readStudioStools(raw string) []string {

	var ends []int
	var out []string
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 3 {
			continue
		}
		t, e := strconv.Atoi(p[0])
		span, z := strconv.Atoi(p[2])
		if e != nil || z != nil || span <= 0 {
			continue
		}
		i := 0
		for i < len(ends) && ends[i] >= t {
			i++
		}
		if i == len(ends) {
			ends = append(ends, 0)
		}
		ends[i] = t + span
		out = append(out, fmt.Sprintf("%s:%d", p[1], i+1))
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
