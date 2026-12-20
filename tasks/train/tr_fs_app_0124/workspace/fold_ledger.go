package main

import (
	"slices"
	"strconv"
	"strings"
)

func readFoldLedger(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	band := numbers(ls[0])
	var out []string
	for _, s := range ls[1:] {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		k, e := strconv.Atoi(p[1])
		if e != nil || k < 1 || 2*k > len(band) || p[0] != "left" && p[0] != "right" {
			continue
		}
		if p[0] == "right" {
			slices.Reverse(band)
		}
		for i := 0; i < k; i++ {
			band[k+i] += band[i]
		}
		band = slices.Clone(band[k:])
		if p[0] == "right" {
			slices.Reverse(band)
		}
		out = append(out, intList(band))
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
