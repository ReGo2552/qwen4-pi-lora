package main

import (
	"sort"
	"strings"
)

func readTourVoices(raw string) []string {

	voices := map[string]map[string]string{}
	var order []string
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) > 0 && p[0] == "?" {
			order = append([]string(nil), p[1:]...)
			continue
		}
		if len(p) < 3 {
			continue
		}
		if voices[p[0]] == nil {
			voices[p[0]] = map[string]string{}
		}
		voices[p[0]][p[1]] = strings.Join(p[2:], " ")
	}
	order = append([]string{"default"}, order...)
	var out []string
	for k, m := range voices {
		for _, lang := range order {
			if text, ok := m[lang]; ok {
				out = append(out, k+":"+text)
				break
			}
		}
	}
	sort.Strings(out)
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
