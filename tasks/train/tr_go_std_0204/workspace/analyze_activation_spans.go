package activationspans

import (
	"fmt"
	"strings"
)

func materializeActivationSpans(doc document) (string, error) {

	type span struct {
		id                 string
		depth, start, stop int
	}
	var spans []span
	stack := map[string][]int{}
	ended := false
	for _, e := range doc {
		if ended {
			return "", fmt.Errorf("trailing event")
		}
		s := stack[e.id]
		switch e.op {
		case "activate":
			stack[e.id] = append(s, len(spans))
			spans = append(spans, span{e.id, len(s) + 1, e.tick, -1})
		case "deactivate":
			if len(s) == 0 {
				return "", fmt.Errorf("empty lifeline %s", e.id)
			}
			i := s[0]
			spans[i].stop = e.tick
			stack[e.id] = s[:len(s)-1]
		case "end":
			for j := range spans {
				if spans[j].stop < 0 {
					spans[j].stop = e.tick
				}
			}
			ended = true
		}
	}
	if !ended {
		return "", fmt.Errorf("missing end")
	}
	var out []string
	for _, s := range spans {
		out = append(out, fmt.Sprintf("%s#%d:%d..%d", s.id, s.depth, s.start, s.stop))
	}
	return strings.Join(out, ","), nil
}

// ActivationSpans reports the outcome for a complete input; failed parses never return partial data.
func ActivationSpans(raw string) (string, error) {
	doc, err := decodeActivationSpans(raw)
	if err != nil {
		return "", err
	}
	return materializeActivationSpans(doc)
}
