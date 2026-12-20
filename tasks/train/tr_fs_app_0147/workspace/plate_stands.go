package main

import (
	"slices"
	"strconv"
	"strings"
)

func readPlateStands(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	a := strings.Fields(ls[0])
	var b []string
	move := func(src, dst *[]string, n int) {
		if n <= 0 || n > len(*src) {
			return
		}
		k := len(*src) - n
		tail := slices.Clone((*src)[k:])
		*src = (*src)[:k]
		slices.Reverse(tail)
		*dst = append(*dst, tail...)
	}
	for _, s := range ls[1:] {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		n, e := strconv.Atoi(p[1])
		if e != nil {
			continue
		}
		if p[0] == "A" {
			move(&a, &b, n)
		} else if p[0] == "B" {
			move(&b, &a, n)
		}
	}
	label := func(x []string) string {
		if len(x) == 0 {
			return "-"
		}
		return strings.Join(x, ",")
	}
	return []string{"A:" + label(a), "B:" + label(b)}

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
