package fielddominance

import (
	"fmt"
	"sort"
	"strings"
)

func materializeFieldDominance(doc document) (string, error) {
	groups := map[string][]candidate{}
	for _, c := range doc.columns {
		groups[c.name] = append(groups[c.name], c)
	}
	var names []string
	for k := range groups {
		names = append(names, k)
	}
	sort.Strings(names)
	var out []string
	for _, k := range names {
		v := groups[k]
		depth := v[0].depth
		for _, c := range v {
			depth = max(depth, c.depth)
		}
		var same, named []candidate
		for _, c := range v {
			if c.depth != depth {
				continue
			}
			same = append(same, c)
			if c.named {
				named = append(named, c)
			}
		}
		if len(named) > 0 {
			same = named
		}
		if len(same) == 1 {
			out = append(out, fmt.Sprintf("%s=%d", k, same[0].index))
		}
	}
	return strings.Join(out, ","), nil
}

// FieldDominance reports the outcome for a complete input; failed parses never return partial data.
func FieldDominance(raw string) (string, error) {
	doc, err := decodeFieldDominance(raw)
	if err != nil {
		return "", err
	}
	return materializeFieldDominance(doc)
}
