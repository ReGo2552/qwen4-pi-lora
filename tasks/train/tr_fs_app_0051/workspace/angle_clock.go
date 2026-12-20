package main

import (
	"fmt"
	"strconv"
	"strings"
)

func angleClock(source string) string {
	s := strings.TrimSpace(source)
	if len(s) != 5 || s[2] != ':' {
		return "invalid"
	}
	for i, c := range s {
		if i != 2 && (c < '0' || c > '9') {
			return "invalid"
		}
	}
	h, e := strconv.Atoi(s[:2])
	m, f := strconv.Atoi(s[3:])
	if e != nil || f != nil || h > 23 || m > 59 {
		return "invalid"
	}
	hour := (h % 12) * 60
	minute := m * 12
	diff := hour - minute
	if diff < 0 {
		diff = -diff
	}
	diff = min(diff, 720-diff)
	return fmt.Sprintf("%.1f", float64(diff)/2)
}
