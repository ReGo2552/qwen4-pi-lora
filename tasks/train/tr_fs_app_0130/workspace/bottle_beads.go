package main

import (
	"fmt"
	"strings"
)

func readBottleBeads(raw string) []string {

	var out []string
	for _, s := range records(raw) {
		n := len(s)
		for k := 1; k <= n; k++ {
			if k > n {
				continue
			}
			ok := true
			for i := k; i < n; i++ {
				if s[i] != s[i%k] {
					ok = false
					break
				}
			}
			if ok {
				out = append(out, fmt.Sprintf("%s*%d", s[:k], n/k))
				break
			}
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
