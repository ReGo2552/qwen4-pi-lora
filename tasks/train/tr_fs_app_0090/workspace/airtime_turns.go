package main

import (
	"sort"
	"strconv"
	"strings"
)

func readAirtimeTurns(raw string) []string {

	name := ""
	since := 0
	totals := map[string]int{}
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		t, e := strconv.Atoi(p[1])
		if e != nil {
			continue
		}
		if name != "" && t > since {
			totals[name] = t - since
		}
		name = p[0]
		if name == "end" {
			name = ""
		}
		since = t
	}
	return counters(totals)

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
