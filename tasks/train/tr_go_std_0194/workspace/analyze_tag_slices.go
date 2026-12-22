package tagslices

import (
	"fmt"
	"strings"
)

func materializeTagSlices(doc document) (string, error) {

	active := map[string]int{}
	var out []string
	for _, line := range doc.lines {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "// tag::") || strings.HasPrefix(s, "// end::") {
			if !strings.HasSuffix(s, "[]") {
				return "", fmt.Errorf("bad marker")
			}
			key := strings.TrimSuffix(s[8:], "[]")
			if key == "" {
				return "", fmt.Errorf("missing tag")
			}
			if strings.HasPrefix(s, "// tag::") {
				active[key] = 1
			} else {
				if active[key] == 0 {
					return "", fmt.Errorf("unmatched end")
				}
				active[key]--
			}
			continue
		}
		include := len(doc.yes) == 0
		skip := false
		for t, depth := range active {
			if depth > 0 {
				include = include || doc.yes[t]
				skip = skip || doc.no[t]
			}
		}
		if include && !skip {
			out = append(out, line)
		}
	}
	for _, depth := range active {
		if depth != 0 {
			return "", fmt.Errorf("unclosed tag")
		}
	}
	return strings.Join(out, "\n"), nil
}

// TagSlices reports the outcome for a complete input; failed parses never return partial data.
func TagSlices(raw string) (string, error) {
	doc, err := decodeTagSlices(raw)
	if err != nil {
		return "", err
	}
	return materializeTagSlices(doc)
}
