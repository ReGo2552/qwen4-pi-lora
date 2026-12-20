package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readMotionSlates(raw string) []string {

	v := numbers(raw)
	if len(v) == 0 || len(v) > 12 {
		return nil
	}
	next := 0
	var out []string
	for degree := 0; ; degree++ {
		out = append(out, fmt.Sprintf("%d:%s", degree, intList(v)))
		next += v[0]
		all := true
		for _, x := range v {
			if x != v[0] {
				all = false
				break
			}
		}
		if all {
			break
		}
		delta := make([]int, len(v)-1)
		for i := range delta {
			delta[i] = v[i+1] - v[i]
		}
		v = delta
	}
	return append(out, fmt.Sprintf("next:%d", next))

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

func intList(ns []int) string {
	if len(ns) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(ns))
	for _, n := range ns {
		parts = append(parts, strconv.Itoa(n))
	}
	return strings.Join(parts, ",")
}
