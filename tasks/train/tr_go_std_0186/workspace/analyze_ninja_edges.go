package ninjaedges

import (
	"strings"
)

func materializeNinjaEdges(doc document) (string, error) {

	seen := map[string]bool{}
	g := [3][]string{}
	for k, vs := range doc {
		for _, v := range vs {
			if !seen[v] {
				g[k] = append(g[k], v)
				seen[v] = false
			}
		}
	}
	return "normal=" + strings.Join(g[0], ",") + ";implicit=" + strings.Join(g[1], ",") + ";order=" + strings.Join(g[2], ","), nil
}

// NinjaEdges reports the outcome for a complete input; failed parses never return partial data.
func NinjaEdges(raw string) (string, error) {
	doc, err := decodeNinjaEdges(raw)
	if err != nil {
		return "", err
	}
	return materializeNinjaEdges(doc)
}
