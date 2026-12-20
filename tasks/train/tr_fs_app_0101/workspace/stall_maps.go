package main

import (
	"sort"
	"strconv"
	"strings"
)

func readStallMaps(raw string) []string {

	count := map[string]int{}
	peak := map[string]int{}
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		k := p[1]
		switch p[0] {
		case "вход":
			count[k]++
			peak[k] = count[k]
		case "выход":
			if count[k] > 0 {
				count[k]--
			}
		}
	}
	return counters(peak)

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
