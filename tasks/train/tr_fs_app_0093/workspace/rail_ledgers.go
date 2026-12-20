package main

import (
	"sort"
	"strconv"
	"strings"
)

func readRailLedgers(raw string) []string {

	prev := map[string]string{}
	amt := map[string]int{}
	for _, s := range records(raw) {
		f := strings.Fields(s)
		if len(f) != 2 {
			continue
		}
		last, known := prev[f[0]]
		if known {
			amt[last+">"+f[1]]++
		}
		prev[f[0]] = f[1]
	}
	return counters(amt)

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

func counters(nums map[string]int) []string {
	keys := make([]string, 0, len(nums))
	for k := range nums {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		out = append(out, k+"="+strconv.Itoa(nums[k]))
	}
	return out
}
