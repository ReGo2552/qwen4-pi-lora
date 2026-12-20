package main

import (
	"slices"
	"strings"
)

func readVoucherPanels(raw string) []string {

	var order, out []string
	for _, l := range records(raw) {
		p := strings.Fields(l)
		if len(p) == 2 && p[0] == "new" && !slices.Contains(order, p[1]) {
			order = append(order, p[1])
		} else if len(p) == 3 && p[0] == "pair" && p[1] != p[2] && slices.Contains(order, p[1]) {
			out = append(out, p[1]+"+"+p[2])
			order = slices.DeleteFunc(order, func(x string) bool { return x == p[1] || x == p[2] })
		}
	}
	left := strings.Join(order, ",")
	if left == "" {
		left = "-"
	}
	return append(out, "open:"+left)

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
