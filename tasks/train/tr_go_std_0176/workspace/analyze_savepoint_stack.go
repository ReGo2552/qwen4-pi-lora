package savepointstack

import (
	"fmt"
	"maps"
	"sort"
	"strings"
)

func materializeSavepointStack(doc document) (string, error) {

	type mark struct {
		id    string
		state map[string]string
	}
	var stack []mark
	state := map[string]string{}
	for _, c := range doc {
		switch c.op {
		case "PUT":
			state[c.k] = c.v
		case "SAVE":
			stack = append(stack, mark{c.k, maps.Clone(state)})
		default:
			j := len(stack) - 1
			for j >= 0 && stack[j].id != c.k {
				j--
			}
			if j < 0 {
				return "", fmt.Errorf("no point %q", c.k)
			}
			if c.op == "BACK" {
				state = maps.Clone(stack[j].state)
				stack = stack[:j]
			} else {
				stack = stack[:j]
			}
		}
	}
	var keys []string
	for k := range state {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for j, k := range keys {
		keys[j] = k + "=" + state[k]
	}
	return strings.Join(keys, ","), nil
}

// SavepointStack reports the outcome for a complete input; failed parses never return partial data.
func SavepointStack(raw string) (string, error) {
	doc, err := decodeSavepointStack(raw)
	if err != nil {
		return "", err
	}
	return materializeSavepointStack(doc)
}
