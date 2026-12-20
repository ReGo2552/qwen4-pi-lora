package main

import (
	"slices"
	"strconv"
	"strings"
)

func readGlassCutter(raw string) []string {

	lines := records(raw)
	if len(lines) == 0 {
		return nil
	}
	p := numbers(lines[0])
	if len(p) < 2 || p[len(p)-1] < 0 {
		return nil
	}
	kerf := p[len(p)-1]
	stock := slices.Clone(p[:len(p)-1])
	var out []string
	for _, s := range lines[1:] {
		for _, n := range numbers(s) {
			if n <= 0 {
				continue
			}
			best := -1
			for i, v := range stock {
				if (v >= n+kerf) && (best < 0 || v < stock[best]) {
					best = i
				}
			}
			label := "skip"
			if best >= 0 {
				label = "cut"
				r := stock[best] - n
				if r > 0 {
					r -= kerf
				}
				if r == 0 {
					stock = append(stock[:best], stock[best+1:]...)
				} else {
					stock[best] = r
				}
			}
			out = append(out, label+":"+intList(stock))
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
