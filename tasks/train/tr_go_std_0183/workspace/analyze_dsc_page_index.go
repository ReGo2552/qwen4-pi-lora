package dscpageindex

import (
	"fmt"
	"strconv"
	"strings"
)

func materializeDscPageIndex(doc document) (string, error) {

	atEnd, trailer, decl := false, false, -1
	var labels []string
	for _, e := range doc {
		switch e.k {
		case "trailer":
			trailer = true
		case "%%Pages:":
			if e.v == "(atend)" && !trailer {
				atEnd = true
				continue
			}
			n, err := strconv.Atoi(e.v)
			if err != nil || n < 0 || decl >= 0 || trailer || atEnd {
				return "", fmt.Errorf("bad count")
			}
			decl = n
		case "%%Page:":
			if trailer {
				return "", fmt.Errorf("page in trailer")
			}
			j := strings.LastIndexAny(e.v, " \t")
			if j < 1 {
				return "", fmt.Errorf("page ordinal")
			}
			no, err := strconv.Atoi(strings.TrimSpace(e.v[j:]))
			name := strings.TrimSpace(e.v[:j])
			if strings.HasPrefix(name, "(") && strings.HasSuffix(name, ")") {
				name = name[1 : len(name)-1]
			} else if strings.ContainsAny(name, " \t") {
				return "", fmt.Errorf("bad label")
			}
			if err != nil || no != len(labels)+1 || name == "" {
				return "", fmt.Errorf("invalid ordinal")
			}
			labels = append(labels, name)
		}
	}
	if decl != len(labels) {
		return "", fmt.Errorf("page count %d does not match %d", decl, len(labels))
	}
	return strings.Join(labels, "|"), nil
}

// DscPageIndex reports the outcome for a complete input; failed parses never return partial data.
func DscPageIndex(raw string) (string, error) {
	doc, err := decodeDscPageIndex(raw)
	if err != nil {
		return "", err
	}
	return materializeDscPageIndex(doc)
}
