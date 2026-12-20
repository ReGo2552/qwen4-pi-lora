package main

import (
	"slices"
	"strings"
)

func readChalkTabs(raw string) []string {

	ls := records(raw)
	seq := make([][]string, len(ls))
	for i, s := range ls {
		seq[i] = strings.Fields(s)
	}
	var out []string
	for i, words := range seq {
		label := strings.Join(words, " ") + " *"
		for k := 1; k <= len(words); k++ {
			unique := true
			for j, other := range seq {
				if i != j && len(other) > k && slices.Equal(words[:k], other[:k]) {
					unique = false
					break
				}
			}
			if unique {
				label = strings.Join(words[:k], " ")
				break
			}
		}
		out = append(out, label)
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
