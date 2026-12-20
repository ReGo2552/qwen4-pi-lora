package main

import (
	"strings"
)

func readOfficeTrays(raw string) []string {

	var trays [][]string
	for _, s := range records(raw) {
		trays = append(trays, strings.Fields(s))
	}
	var out []string
	for round := 0; ; round++ {
		var take []string
		for k := range trays {
			i := k
			if round%2 == 0 {
				i = len(trays) - 1 - k
			}
			if len(trays[i]) > round {
				take = append(take, trays[i][round])
			}
		}
		if len(take) == 0 {
			break
		}
		out = append(out, strings.Join(take, " "))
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
