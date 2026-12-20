package inklinedemerits

import (
	"fmt"
	"math"
	"strings"
)

func describeInkLineDemerits(doc []message) (string, error) {

	if len(doc) == 0 || doc[0].verb != "WIDTH" {
		return "", fmt.Errorf("width header required")
	}
	limit := doc[0].number[0]
	var groups []string
	var words []message
	paragraph := func() {
		if len(words) == 0 {
			return
		}
		n := len(words)
		cost := make([]int, n+1)
		next := make([]int, n)
		for i := n - 1; i >= 0; i-- {
			cost[i] = math.MaxInt
			line := 0
			for j := i; j < n; j++ {
				if j > i {
					line++
				}
				line += words[j].number[1]
				if line > limit {
					break
				}
				v := cost[j+1]
				if j+1 <= n {
					sp := limit - line
					v += sp * sp
				}
				if v <= cost[i] {
					cost[i] = v
					next[i] = j + 1
				}
			}
		}
		var rows []string
		for at := 0; at < n; {
			var names []string
			for _, w := range words[at:next[at]] {
				names = append(names, w.text[0])
			}
			rows = append(rows, strings.Join(names, " "))
			at = next[at]
		}
		groups = append(groups, strings.Join(rows, "\n"))
		words = nil
	}
	for _, m := range doc[1:] {
		switch m.verb {
		case "BREAK":
			paragraph()
		case "WORD":
			if m.number[1] > limit {
				return "", fmt.Errorf("word too wide")
			}
			words = append(words, m)
		default:
			return "", fmt.Errorf("unexpected header")
		}
	}
	paragraph()
	return strings.Join(groups, "\n\n"), nil

}

// InkLineDemerits validates a complete document before releasing the resulting report.
func InkLineDemerits(raw string) (string, error) {
	doc, err := parseInkLineDemerits(raw)
	if err != nil {
		return "", err
	}
	return describeInkLineDemerits(doc)
}
