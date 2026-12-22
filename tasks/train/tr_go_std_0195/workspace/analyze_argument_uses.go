package argumentuses

import (
	"fmt"
	"sort"
	"strings"
)

func materializeArgumentUses(doc document) (string, error) {

	kinds := map[int]string{}
	mode := 0
	next := 1
	for _, a := range doc {
		m := 1
		p := a.pos
		if p == 0 {
			m = 2
			next++
			p = next
		}
		if mode != 0 && m != mode {
			return "", fmt.Errorf("mixed argument modes")
		}
		mode = m
		if prev, ok := kinds[p]; ok && prev != a.kind {
			return "", fmt.Errorf("argument %d has conflicting types", p)
		}
		kinds[p] = a.kind
	}
	var keys []int
	for p := range kinds {
		keys = append(keys, p)
	}
	sort.Ints(keys)
	var out []string
	for _, p := range keys {
		out = append(out, fmt.Sprintf("%d:%s", p, kinds[p]))
	}
	return strings.Join(out, ","), nil
}

// ArgumentUses reports the outcome for a complete input; failed parses never return partial data.
func ArgumentUses(raw string) (string, error) {
	doc, err := decodeArgumentUses(raw)
	if err != nil {
		return "", err
	}
	return materializeArgumentUses(doc)
}
