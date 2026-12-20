package footnotebacklinks

import (
	"fmt"
	"strings"
)

func describeFootnoteBacklinks(doc article) (string, error) {

	counts := map[string]int{}
	var order []string
	for _, id := range doc.refs {
		if _, ok := doc.defs[id]; !ok {
			return "", fmt.Errorf("undefined note %s", id)
		}
		if counts[id] < 2 {
			order = append(order, id)
		}
		counts[id]++
	}
	var out []string
	for i, id := range order {
		out = append(out, fmt.Sprintf("%d %s %d %s", i+1, id, counts[id], doc.defs[id]))
	}
	return strings.Join(out, "\n"), nil

}

// FootnoteBacklinks validates a complete document before releasing the resulting report.
func FootnoteBacklinks(raw string) (string, error) {
	doc, err := parseFootnoteBacklinks(raw)
	if err != nil {
		return "", err
	}
	return describeFootnoteBacklinks(doc)
}
