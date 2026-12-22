package casesections

import (
	"fmt"
	"strings"
)

func materializeCaseSections(doc document) (string, error) {

	type scope struct {
		parent   bool
		sel, arm int
		fallback bool
	}
	var stack []scope
	active := true
	var out []string
	for _, t := range doc {
		switch t.keyword {
		case "IF":
			s := scope{parent: active, sel: t.n}
			stack = append(stack, s)
			active = s.sel == 0
		case "OR", "ELSE":
			if len(stack) == 0 {
				return "", fmt.Errorf("orphan arm")
			}
			s := &stack[len(stack)-1]
			if s.fallback {
				return "", fmt.Errorf("arm after else")
			}
			if t.keyword == "OR" {
				s.arm++
				active = s.parent && s.sel == s.arm
			} else {
				s.fallback = true
				active = s.parent && (s.sel < 0 || s.sel > s.arm)
			}
		case "END":
			if len(stack) == 0 {
				return "", fmt.Errorf("orphan end")
			}
			active = stack[len(stack)-1].parent
			stack = stack[:len(stack)-1]
		default:
			if active {
				out = append(out, t.keyword)
			}
		}
	}
	if len(stack) != 0 {
		return "", fmt.Errorf("unclosed case")
	}
	return strings.Join(out, " "), nil
}

// CaseSections reports the outcome for a complete input; failed parses never return partial data.
func CaseSections(raw string) (string, error) {
	doc, err := decodeCaseSections(raw)
	if err != nil {
		return "", err
	}
	return materializeCaseSections(doc)
}
