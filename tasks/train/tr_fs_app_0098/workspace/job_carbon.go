package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readJobCarbon(raw string) []string {

	amount := map[string]int{}
	var order []string
	for _, line := range records(raw) {
		p := strings.Fields(line)
		if len(p) == 3 && p[0] == "sale" {
			n, e := strconv.Atoi(p[2])
			_, seen := amount[p[1]]
			if (!seen || amount[p[1]] == 0) && e == nil && n > 0 {
				order = append(order, p[1])
				amount[p[1]] = n
			}
		} else if len(p) == 2 && p[0] == "void" {
			if _, ok := amount[p[1]]; ok {
				amount[p[1]] = 0
			}
		}
	}
	var out []string
	total := 0
	for _, k := range order {
		v := amount[k]
		if v > 0 {
			out = append(out, fmt.Sprintf("%s:%d", k, v))
			total += v
		}
	}
	return append(out, fmt.Sprintf("total:%d", total))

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
