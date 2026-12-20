package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func readClockText(raw string) []string {

	var out []string
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		clock, e := time.Parse("15:04", p[0])
		off, z := strconv.Atoi(p[1])
		if e != nil || z != nil || len(p[0]) != 5 || off < -840 || off > 840 {
			continue
		}
		m := clock.Hour()*60 + clock.Minute() + off
		day := 0
		if m < 0 {
			day = -1
			m += 1440
		} else if m >= 1440 {
			day = 1
			m -= 1440
		}
		out = append(out, fmt.Sprintf("%d@%02d:%02d", day, m/60, m%60))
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
