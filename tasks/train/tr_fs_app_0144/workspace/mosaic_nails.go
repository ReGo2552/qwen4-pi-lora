package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readMosaicNails(raw string) []string {

	v := numbers(raw)
	if len(v) == 0 {
		return nil
	}
	start, end, cost := 0, 0, v[0]
	for a := range v {
		n := 0
		for b := a; b < len(v); b++ {
			n += v[b]
			if n < cost || n == cost && b-a <= end-start {
				cost = n
				start, end = a, b
			}
		}
	}
	return []string{fmt.Sprintf("%d-%d:%d", start+1, end+1, cost)}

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
