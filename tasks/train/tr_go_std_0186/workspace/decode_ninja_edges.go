package ninjaedges

import (
	"fmt"
	"strings"
)

type document [][]string

func decodeNinjaEdges(raw string) (document, error) {

	var words []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			words = append(words, b.String())
			b.Reset()
		}
	}
	delimiter := -1
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch c {
		case '$':
			i++
			if i == len(raw) {
				return nil, fmt.Errorf("dangling dollar")
			}
			x := raw[i]
			if x == '\n' {
				for i+1 < len(raw) && (raw[i+1] == ' ' || raw[i+1] == '\t') {
					i++
				}
				flush()
				continue
			}
			if x != ' ' && x != '$' && x != ':' {
				return nil, fmt.Errorf("unsupported escape")
			}
			b.WriteByte(x)
		case ':':
			if delimiter != -1 {
				return nil, fmt.Errorf("unexpected colon")
			}
			flush()
			delimiter = len(words)
		case ' ', '\t', '\n':
			flush()
		default:
			b.WriteByte(c)
		}
	}
	flush()
	if len(words) < 3 || words[0] != "build" || delimiter < 2 || delimiter >= len(words) {
		return nil, fmt.Errorf("not a build line")
	}
	out := make(document, 3)
	group := 0
	for _, w := range words[delimiter+1:] {
		if w == "|" || w == "||" {
			next := len(w)
			if next <= group {
				return nil, fmt.Errorf("group order")
			}
			group = next
			continue
		}
		out[group] = append(out[group], w)
	}
	return out, nil
}
