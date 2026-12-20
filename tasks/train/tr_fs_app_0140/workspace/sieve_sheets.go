package main

import (
	"strings"
)

func readSieveSheets(raw string) []string {

	var base, out []string
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) == 0 {
			continue
		}
		if p[0] == "base" {
			base = append([]string(nil), p[1:]...)
		} else if p[0] == "mask" {
			stock := map[string]int{}
			for _, k := range p[1:] {
				stock[k]++
			}
			var keep []string
			for _, k := range base {
				if stock[k] > 0 {
					continue
				}
				keep = append(keep, k)
			}
			row := strings.Join(keep, ",")
			if row == "" {
				row = "-"
			}
			out = append(out, row)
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
