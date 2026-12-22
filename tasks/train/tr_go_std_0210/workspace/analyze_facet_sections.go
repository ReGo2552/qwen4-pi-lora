package facetsections

import (
	"strings"
)

func materializeFacetSections(doc document) (string, error) {

	var rows []string
	for _, t := range doc.Triangles {
		var hit []pt
		for i, a := range t {
			b := t[(i+1)%3]
			if min(a[2], b[2]) <= doc.Level && doc.Level < max(a[2], b[2]) {
				hit = append(hit, cut(a, b, doc.Level))
			}
		}
		if len(hit) != 2 {
			continue
		}
		a, b := hit[0], hit[1]
		cmp := a.x.Cmp(b.x)
		if cmp == 0 && a.y.Cmp(b.y) == 0 {
			continue
		}
		if a.text() > b.text() {
			a, b = b, a
		}
		rows = append(rows, a.text()+":"+b.text())
	}
	return strings.Join(rows, "\n"), nil
}

// FacetSections reports the outcome for a complete input; failed parses never return partial data.
func FacetSections(raw string) (string, error) {
	doc, err := decodeFacetSections(raw)
	if err != nil {
		return "", err
	}
	return materializeFacetSections(doc)
}
