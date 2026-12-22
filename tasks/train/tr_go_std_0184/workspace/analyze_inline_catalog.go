package inlinecatalog

import (
	"fmt"
	"strings"
)

func materializeInlineCatalog(doc document) (string, error) {

	var rows []string
	for _, u := range doc {
		body := u.src.text
		if u.has {
			if len(u.src.marks) != len(u.tgt.marks) {
				return "", fmt.Errorf("unit %s: placeholder mismatch", u.id)
			}
			body = u.tgt.text
		}
		rows = append(rows, u.id+"="+body)
	}
	return strings.Join(rows, "\n"), nil
}

// InlineCatalog reports the outcome for a complete input; failed parses never return partial data.
func InlineCatalog(raw string) (string, error) {
	doc, err := decodeInlineCatalog(raw)
	if err != nil {
		return "", err
	}
	return materializeInlineCatalog(doc)
}
