package main

import (
	"strings"
)

func readPairedHands(raw string) []string {

	var out []string
	waiting := ""
	for _, deal := range records(raw) {
		waiting = ""
		for _, label := range strings.Fields(deal) {
			if waiting == "" {
				waiting = label
			} else {
				out = append(out, waiting+"/"+label)
				waiting = ""
			}
		}
	}
	if waiting != "" {
		out = append(out, waiting+"/bye")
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
