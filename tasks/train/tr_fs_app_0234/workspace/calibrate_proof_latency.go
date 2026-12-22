package main

import (
	"strconv"
	"strings"
)

// measureProofLatency computes the proof-latency reading before publication.
func measureProofLatency(raw string) int {

	opens := map[string]int{}
	total := 0
	for _, p := range strings.Fields(raw) {
		a := strings.Split(p, ":")
		if len(a) != 3 {
			continue
		}
		t, err := strconv.Atoi(a[2])
		if err != nil {
			continue
		}
		since, live := opens[a[1]]
		switch a[0] {
		case "open":
			opens[a[1]] = t
		case "revise":
			opens[a[1]] = t
		case "pass":
			if live {
				total += t - since
				delete(opens, a[1])
			}
		}
	}
	return total
}
