package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readGaugeStrips(raw string) []string {

	v := numbers(raw)
	var out []string
	for i := 0; i < len(v); {
		j := i + 1
		for j < len(v) && v[j] == v[i] {
			j++
		}
		if i > 0 && j < len(v) {
			kind := ""
			if v[i] > v[i-1] || v[i] > v[j] {
				kind = "peak"
			} else if v[i] < v[i-1] && v[i] < v[j] {
				kind = "dip"
			}
			if kind != "" {
				out = append(out, fmt.Sprintf("%d:%d:%s", i+1, j, kind))
			}
		}
		i = j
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
