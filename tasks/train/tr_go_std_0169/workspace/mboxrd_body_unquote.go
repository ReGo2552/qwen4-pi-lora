package mboxrdbodyunquote

import (
	"strings"
)

func MboxrdBodyUnquote(raw string) (string, error) {

	var out strings.Builder
	for len(raw) > 0 {
		line := raw
		if i := strings.IndexByte(raw, '\n'); i >= 0 {
			line = raw[:i+1]
		}
		raw = raw[len(line):]
		at := 0
		for at < len(line) && line[at] == '>' {
			at++
		}
		if at > 0 && strings.HasPrefix(line[at:], "From ") {
			line = line[at:]
		}
		out.WriteString(line)
	}
	return out.String(), nil

}
