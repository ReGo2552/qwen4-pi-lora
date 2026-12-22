package main

import (
	"strings"
)

// measureParcelReading computes the parcel-reading reading before publication.
func measureParcelReading(raw string) int {

	h := strings.Split(raw, "|")
	if len(h) != 2 {
		return 0
	}
	freq := map[string]int{}
	for _, x := range strings.Fields(h[0]) {
		freq[x]++
	}
	for _, x := range strings.Fields(h[1]) {
		freq[x]--
	}
	extra, missing := 0, 0
	for _, n := range freq {
		if n > 0 {
			extra += n
		} else {
			missing -= n
		}
	}
	return extra + missing
}
