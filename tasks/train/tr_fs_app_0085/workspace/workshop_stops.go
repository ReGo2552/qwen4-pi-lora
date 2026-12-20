package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func readWorkshopStops(raw string) []string {

	lines := records(raw)
	if len(lines) < 1 {
		return nil
	}
	v := numbers(lines[0])
	if len(v) != 1 || v[0] < 1 {
		return nil
	}
	width := v[0]
	stops := []int{0, width}
	var out []string
	for _, line := range lines[1:] {
		for _, x := range numbers(line) {
			i := sort.SearchInts(stops, x)
			if x <= 0 || x >= width || stops[i] == x {
				continue
			}
			stops = append(stops, 0)
			copy(stops[i+1:], stops[i:])
			stops[i] = x
			max, n := 0, 0
			for j := 1; j < len(stops); j++ {
				gap := stops[j] - stops[j-1]
				if gap >= max {
					max = gap
					n = 0
				}
				if gap == max {
					n++
				}
			}
			out = append(out, fmt.Sprintf("%d:%d", max, n))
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
