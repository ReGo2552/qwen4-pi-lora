package tagslices

import (
	"fmt"
	"strings"
)

type document struct {
	yes, no map[string]bool
	lines   []string
}

func decodeTagSlices(raw string) (document, error) {

	var d document
	d.yes = map[string]bool{}
	d.no = map[string]bool{}
	header, body, ok := strings.Cut(raw, "\n")
	if !ok {
		return d, fmt.Errorf("selector line required")
	}
	d.lines = strings.Split(body, "\n")
	if header != "" {
		for _, item := range strings.Split(header, ",") {
			item = strings.TrimSpace(item)
			neg := strings.HasPrefix(item, "!")
			if neg {
				item = strings.TrimSpace(item)
			}
			if item == "" {
				return d, fmt.Errorf("empty selector")
			}
			if neg {
				d.no[item] = true
			} else {
				d.yes[item] = true
			}
		}
	}
	return d, nil
}
