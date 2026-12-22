package dscpageindex

import (
	"fmt"
	"strings"
)

type entry struct{ k, v string }
type document []entry

func decodeDscPageIndex(raw string) (document, error) {

	depth := 0
	var out document
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(line, "%%BeginDocument:") {
			depth++
			continue
		}
		if line == "%%EndDocument" {
			if depth == 0 {
				return nil, fmt.Errorf("unexpected end")
			}
			depth = 0
			continue
		}
		if depth > 0 {
			continue
		}
		if line == "%%Trailer" {
			out = append(out, entry{"trailer", ""})
			continue
		}
		for _, prefix := range []string{"%%Pages:", "%%Page:"} {
			if strings.HasPrefix(line, prefix) {
				out = append(out, entry{prefix, strings.TrimSpace(line[len(prefix):])})
			}
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("unclosed document")
	}
	return out, nil
}
