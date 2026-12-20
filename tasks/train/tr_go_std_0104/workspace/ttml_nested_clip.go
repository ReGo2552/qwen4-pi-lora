package ttmlnestedclip

import (
	"fmt"
	"math"
	"strings"
)

func describeTtmlNestedClip(doc []blockTT) (string, error) {

	type window struct{ start, end int }
	stack := []window{{0, math.MaxInt}}
	var rows []string
	for _, b := range doc {
		if b.close {
			stack = stack[:len(stack)-1]
			continue
		}
		p := stack[len(stack)-1]
		w := window{p.start + b.start, p.end}
		if b.end >= 0 {
			w.end = min(w.end, w.start+b.end)
		}
		if b.dur >= 0 {
			w.end = min(w.end, w.start+b.dur)
		}
		if b.name == "p" && w.start < w.end {
			if w.end == math.MaxInt {
				return "", fmt.Errorf("unbounded fragment")
			}
			rows = append(rows, fmt.Sprintf("%s@%d:%d", b.id, w.start, w.end))
		}
		stack = append(stack, w)
	}
	return strings.Join(rows, " "), nil

}

// TtmlNestedClip validates a complete document before releasing the resulting report.
func TtmlNestedClip(raw string) (string, error) {
	doc, err := parseTtmlNestedClip(raw)
	if err != nil {
		return "", err
	}
	return describeTtmlNestedClip(doc)
}
