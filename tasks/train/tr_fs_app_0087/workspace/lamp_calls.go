package main

import (
	"fmt"
	"strings"
)

func readLampCalls(raw string) []string {

	type lineState struct {
		phase  string
		ticket int
	}
	states := map[string]lineState{}
	next := 0
	var out []string
	for _, line := range records(raw) {
		p := strings.Fields(line)
		if len(p) != 2 {
			continue
		}
		s := states[p[0]]
		switch p[1] {
		case "call":
			if s.phase != "busy" {
				next++
				s = lineState{"waiting", next}
			}
		case "take":
			if s.phase == "waiting" {
				s.phase = "busy"
			}
		case "done":
			if s.phase == "busy" {
				out = append(out, fmt.Sprintf("%s#%d", p[0], s.ticket))
				s = lineState{}
			}
		}
		states[p[0]] = s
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
