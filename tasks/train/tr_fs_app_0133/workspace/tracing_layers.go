package main

import (
	"slices"
	"strings"
)

func readTracingLayers(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	layers := strings.Fields(ls[0])
	var out []string
	for _, l := range ls[1:] {
		for _, key := range strings.Fields(l) {
			hit := -1
			for i := range layers {
				if layers[i] == key {
					hit = i
					break
				}
			}
			if hit < 0 {
				continue
			}
			layers = slices.Delete(layers, hit, hit+1)
			display := slices.Clone(layers)
			slices.Reverse(display)
			s := strings.Join(display, "/")
			if s == "" {
				s = "empty"
			}
			out = append(out, s)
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
