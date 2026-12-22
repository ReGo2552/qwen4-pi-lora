package indirectnodes

import (
	"fmt"
	"sort"
	"strings"
)

func materializeIndirectNodes(doc document) (string, error) {

	var rows []string
	for _, p := range doc.Tags {
		j := sort.Search(len(doc.Parts), func(i int) bool { return doc.Parts[i].Base >= p }) - 1
		if j < 0 {
			return "", fmt.Errorf("tag before first file")
		}
		v := doc.Parts[j]
		i := p - v.Base
		if i < 0 || i >= len(v.Body) || !strings.HasPrefix(v.Body[i:], "\x1f\n") {
			return "", fmt.Errorf("tag %d does not reference a node", p)
		}
		title, _, ok := strings.Cut(v.Body[i+2:], "\n")
		if !ok || title == "" {
			return "", fmt.Errorf("empty node title")
		}
		rows = append(rows, fmt.Sprintf("%s@%d=%s", v.Name, len(v.Preamble)+i, title))
	}
	return strings.Join(rows, "\n"), nil
}

// IndirectNodes reports the outcome for a complete input; failed parses never return partial data.
func IndirectNodes(raw string) (string, error) {
	doc, err := decodeIndirectNodes(raw)
	if err != nil {
		return "", err
	}
	return materializeIndirectNodes(doc)
}
