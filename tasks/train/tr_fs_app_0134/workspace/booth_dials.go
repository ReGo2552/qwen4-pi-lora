package main

import (
	"sort"
	"strconv"
	"strings"
)

func readBoothDials(raw string) []string {

	prev := map[string]int{}
	tot := map[string]int{}
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		n, e := strconv.Atoi(p[1])
		if e != nil || n < 0 {
			continue
		}
		old, ok := prev[p[0]]
		delta := 0
		if ok {
			if n >= old {
				delta = n - old
			} else {
				delta = 0
			}
		}
		tot[p[0]] += delta
		prev[p[0]] = n
	}
	return counters(tot)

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
