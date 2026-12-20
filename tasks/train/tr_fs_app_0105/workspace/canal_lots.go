package main

import (
	"strconv"
	"strings"
)

func readCanalLots(raw string) []string {

	level, peak := 0, 0
	var out []string
	for _, v := range numbers(raw) {
		old := level
		level = max(0, level+v)
		peak = max(peak, level)
		if level == 0 && old >= 0 {
			out = append(out, strconv.Itoa(peak))
			peak = 0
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
