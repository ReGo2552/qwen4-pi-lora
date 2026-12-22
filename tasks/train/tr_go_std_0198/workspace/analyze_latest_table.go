package latesttable

import (
	"fmt"
	"strings"
)

func materializeLatestTable(doc document) (string, error) {

	parents := map[string]int{}
	children := map[string]int{}
	scope := ""
	seen := map[string]bool{}
	var rows []string
	for _, e := range doc {
		if e.group {
			p := e.path[0]
			if len(e.path) == 1 {
				parents[p]++
				scope = fmt.Sprintf("%s[%d]", p, parents[p]-1)
			} else {
				if parents[p] == 0 {
					return "", fmt.Errorf("missing enclosing table")
				}
				parent := fmt.Sprintf("%s[%d]", p, parents[p]-1)
				key := parent + "." + e.path[1]
				i := children[e.path[1]]
				children[e.path[1]]++
				scope = fmt.Sprintf("%s[%d]", key, i)
			}
			continue
		}
		if scope == "" {
			return "", fmt.Errorf("assignment outside table")
		}
		id := scope + "." + e.key
		if seen[id] {
			return "", fmt.Errorf("duplicate field %s", id)
		}
		seen[id] = true
		rows = append(rows, id+"="+e.value)
	}
	return strings.Join(rows, "\n"), nil
}

// LatestTable reports the outcome for a complete input; failed parses never return partial data.
func LatestTable(raw string) (string, error) {
	doc, err := decodeLatestTable(raw)
	if err != nil {
		return "", err
	}
	return materializeLatestTable(doc)
}
