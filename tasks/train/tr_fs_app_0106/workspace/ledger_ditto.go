package main

import (
	"strings"
)

func readLedgerDitto(raw string) []string {

	var last, out []string
	for _, s := range records(raw) {
		cells := strings.Split(s, "\t")
		for j, v := range cells {
			if v == "=" {
				if j < len(last) {
					cells[j] = last[j]
				} else {
					cells[j] = "-"
				}
			}
		}
		out = append(out, strings.Join(cells, "|"))
		if len(cells) >= len(last) {
			last = append([]string(nil), cells...)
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
