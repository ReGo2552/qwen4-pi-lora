package varyaxisunion

import (
	"net/http"
	"strings"
)

func RegisterAxis(h http.Header, axis string) {
	names := []string{}
	seen := map[string]bool{}
	candidates := append([]string(nil), h.Values("Vary")...)
	candidates = append(candidates, axis)
	for _, line := range candidates {
		for _, part := range strings.Split(line, ",") {
			n := strings.TrimSpace(part)
			if n == "*" {
				h.Set("Vary", "*")
				return
			}
			k := n
			if n != "" && !seen[k] {
				seen[k] = true
				names = append(names, n)
			}
		}
	}
	h.Del("Vary")
	if len(names) > 0 {
		h.Set("Vary", strings.Join(names, ", "))
	}
}
